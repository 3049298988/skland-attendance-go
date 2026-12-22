// Package skland 实现森空岛（鹰角网络）签到相关 API 客户端。
//
// 该包是对上游 TypeScript 库 skland-kit（https://github.com/AEtherside/skland-kit）
// 的 Go 语言重写，保留相同的接口语义与加密/签名流程，用于获取 OAuth 授权码、
// 换取凭据、查询角色绑定以及执行明日方舟 / 终末地每日签到。
package skland

import (
	"bytes"
	"compress/gzip"
	"crypto/aes"
	"crypto/cipher"
	"crypto/des"
	"crypto/md5"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"
	"time"

	"github.com/3049298988/skland-attendance-go/internal/netutil"
)

// 数美科技（SM）设备指纹配置，与官方 web 端保持一致。
const (
	smOrganization = "UWXspnCCJN4sfYlNfqps"
	smAppID        = "default"
	smPublicKey    = "MIGfMA0GCSqGSIb3DQEBAQUAA4GNADCBiQKBgQCmxMNr7n8ZeT0tE1R9j/mPixoinPkeM+k4VGIn/s0k7N5rJAfnZ0eMER+QhwFvshzo0LNmeUkpR8uIlU/GEVr8mN28sKmwd2gpygqj0ePnBmOW4v0ZVwbSYK+izkhVFk2V/doLoMbWy6b+UnA8mkjvg0iYWRByfRsK2gdl7llqCwIDAQAB"
	smDeviceURL    = "https://fp-it.portal101.cn/deviceprofile/v4"
)

// 浏览器环境指纹常量（模拟 Windows Edge 浏览器）。
const (
	envPlugins    = "MicrosoftEdgePDFPluginPortableDocumentFormatinternal-pdf-viewer1,MicrosoftEdgePDFViewermhjfbmdgcfjbbpaeojofohoefgiehjai1"
	envUA         = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/129.0.0.0 Safari/537.36 Edg/129.0.0.0"
	envCanvas     = "259ffe69"
	envPlatform   = "Win32"
	envURL        = "https://www.skland.com/"
	envRes        = "1920_1080_24_1.25"
	envClientSize = "0_0_1080_1920_1920_1080_1920_1080"
	envStatus     = "0011"
)

// desFieldRule 描述单个字段的 DES 加密规则。
type desFieldRule struct {
	encrypt bool   // 是否需要 DES 加密
	key     string // DES 密钥（8 字节）
	obf     string // 混淆后的字段名
}

// desRules 是数美指纹各字段的加密/改名规则表，与上游 DES_RULE 一致。
var desRules = map[string]desFieldRule{
	"appId":        {true, "uy7mzc4h", "xx"},
	"box":          {false, "", "jf"},
	"canvas":       {true, "snrn887t", "yk"},
	"clientSize":   {true, "cpmjjgsu", "zx"},
	"organization": {true, "78moqjfc", "dp"},
	"os":           {true, "je6vk6t4", "pj"},
	"platform":     {true, "pakxhcd2", "gm"},
	"plugins":      {true, "v51m3pzl", "kq"},
	"pmf":          {true, "2mdeslu3", "vw"},
	"protocol":     {false, "", "protocol"},
	"referer":      {true, "y7bmrjlc", "ab"},
	"res":          {true, "whxqm2a7", "hf"},
	"rtype":        {true, "x8o2h2bl", "lo"},
	"sdkver":       {true, "9q3dcxp2", "sc"},
	"status":       {true, "2jbrxxw4", "an"},
	"subVersion":   {true, "eo3i2puh", "ns"},
	"svm":          {true, "fzj3kaeh", "qr"},
	"time":         {true, "q2t3odsk", "nb"},
	"timezone":     {true, "1uv05lj5", "as"},
	"tn":           {true, "x9nzj1bp", "py"},
	"trees":        {true, "acfs0xo4", "pi"},
	"ua":           {true, "k92crp1t", "bj"},
	"url":          {true, "y95hjkoo", "cf"},
	"version":      {false, "", "version"},
	"vpw":          {true, "r9924ab5", "ca"},
}

// md5Hex 返回字符串的 MD5 十六进制摘要（小写）。
func md5Hex(s string) string {
	h := md5.Sum([]byte(s))
	return hex.EncodeToString(h[:])
}

// desECBEncrypt 使用单 DES、ECB 模式、无填充（末尾补 \0 到 8 字节整数倍）加密，返回 base64。
// 对应上游 mima.t_des(64) + ecb(NO_PAD) 的行为。
func desECBEncrypt(message, key string) (string, error) {
	pad := 8 - len(message)%8
	data := message + strings.Repeat("\x00", pad)
	block, err := des.NewCipher([]byte(key))
	if err != nil {
		return "", err
	}
	out := make([]byte, len(data))
	for i := 0; i < len(data); i += 8 {
		block.Encrypt(out[i:i+8], []byte(data[i:i+8]))
	}
	return base64.StdEncoding.EncodeToString(out), nil
}

// rsaEncrypt 使用 RSA PKCS#1 v1.5 加密，返回 base64。
func rsaEncrypt(message string) (string, error) {
	der, err := base64.StdEncoding.DecodeString(smPublicKey)
	if err != nil {
		return "", err
	}
	pub, err := x509.ParsePKIXPublicKey(der)
	if err != nil {
		return "", err
	}
	rpub, ok := pub.(*rsa.PublicKey)
	if !ok {
		return "", fmt.Errorf("公钥类型错误")
	}
	enc, err := rsa.EncryptPKCS1v15(rand.Reader, rpub, []byte(message))
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(enc), nil
}

// aesCBCEncrypt 使用 AES-CBC（固定 IV 0102030405060708，PKCS7 填充）加密，返回十六进制。
func aesCBCEncrypt(message, key string) (string, error) {
	block, err := aes.NewCipher([]byte(key))
	if err != nil {
		return "", err
	}
	iv := []byte("0102030405060708")
	pad := aes.BlockSize - len(message)%aes.BlockSize
	data := append([]byte(message), bytes.Repeat([]byte{byte(pad)}, pad)...)
	out := make([]byte, len(data))
	cipher.NewCBCEncrypter(block, iv).CryptBlocks(out, data)
	return hex.EncodeToString(out), nil
}

// getTn 计算数美指纹的 tn 校验值：按 key 排序后拼接各字段值（数字乘以 10000）。
func getTn(obj map[string]interface{}) string {
	keys := make([]string, 0, len(obj))
	for k := range obj {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		switch v := obj[k].(type) {
		case float64:
			parts = append(parts, fmt.Sprintf("%d", int64(v*10000)))
		case int:
			parts = append(parts, fmt.Sprintf("%d", int64(v)*10000))
		case int64:
			parts = append(parts, fmt.Sprintf("%d", v*10000))
		case map[string]interface{}:
			parts = append(parts, getTn(v))
		default:
			parts = append(parts, fmt.Sprintf("%v", v))
		}
	}
	return strings.Join(parts, "")
}

// gzipObject 将对象序列化为紧凑 JSON（带空格），gzip 压缩后修改第 9 字节为 19，返回 base64。
func gzipObject(obj map[string]interface{}) (string, error) {
	b, err := json.Marshal(obj)
	if err != nil {
		return "", err
	}
	s := strings.ReplaceAll(string(b), `":"`, `": "`)
	s = strings.ReplaceAll(s, `","`, `", "`)
	var buf bytes.Buffer
	w := gzip.NewWriter(&buf)
	if _, err := w.Write([]byte(s)); err != nil {
		return "", err
	}
	if err := w.Close(); err != nil {
		return "", err
	}
	comp := buf.Bytes()
	if len(comp) > 9 {
		comp[9] = 19
	}
	return base64.StdEncoding.EncodeToString(comp), nil
}

// randomUUID 生成一个 v4 UUID 字符串。
func randomUUID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// buildSmID 生成数美指纹所需的 smid 字段。
func buildSmID() string {
	v := time.Now().Format("20060102150405") + md5Hex(randomUUID()) + "00"
	return v + md5Hex("smsk_web_" + v)[:14] + "0"
}

// fetchDeviceID 请求数美设备指纹接口，返回 "B" 前缀的设备 ID（dId）。
func fetchDeviceID() (string, error) {
	uid := randomUUID()
	priID := md5Hex(uid)[:16]
	ep, err := rsaEncrypt(uid)
	if err != nil {
		return "", err
	}
	now := time.Now().UnixMilli()

	target := map[string]interface{}{
		"plugins":      envPlugins,
		"ua":           envUA,
		"canvas":       envCanvas,
		"timezone":     -480,
		"platform":     envPlatform,
		"url":          envURL,
		"referer":      "",
		"res":          envRes,
		"clientSize":   envClientSize,
		"status":       envStatus,
		"vpw":          randomUUID(),
		"svm":          now,
		"trees":        randomUUID(),
		"pmf":          now,
		"protocol":     102,
		"organization": smOrganization,
		"appId":        smAppID,
		"os":           "web",
		"version":      "3.0.0",
		"sdkver":       "3.0.0",
		"box":          "",
		"rtype":        "all",
		"smid":         buildSmID(),
		"subVersion":   "1.0.0",
		"time":         0,
	}
	target["tn"] = md5Hex(getTn(target))

	// 按规则逐字段加密并改名。
	encrypted := make(map[string]interface{}, len(target))
	for k, v := range target {
		rule, ok := desRules[k]
		if !ok {
			encrypted[k] = v
			continue
		}
		if rule.encrypt {
			enc, err := desECBEncrypt(fmt.Sprintf("%v", v), rule.key)
			if err != nil {
				return "", err
			}
			encrypted[rule.obf] = enc
		} else {
			encrypted[rule.obf] = v
		}
	}

	gz, err := gzipObject(encrypted)
	if err != nil {
		return "", err
	}
	data, err := aesCBCEncrypt(gz, priID)
	if err != nil {
		return "", err
	}

	body := map[string]interface{}{
		"appId":        smAppID,
		"compress":     2,
		"data":         data,
		"encode":       5,
		"ep":           ep,
		"organization": smOrganization,
		"os":           "web",
	}
	bb, _ := json.Marshal(body)
	client := netutil.NewHTTPClient(30 * time.Second)
	resp, err := client.Post(smDeviceURL, "application/json", bytes.NewReader(bb))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	var res struct {
		Code   int `json:"code"`
		Detail struct {
			DeviceID string `json:"deviceId"`
		} `json:"detail"`
	}
	if err := json.Unmarshal(raw, &res); err != nil {
		return "", fmt.Errorf("解析设备指纹响应失败: %w", err)
	}
	if res.Code != 1100 {
		return "", fmt.Errorf("设备指纹获取失败 (code=%d): %s", res.Code, string(raw))
	}
	return "B" + res.Detail.DeviceID, nil
}
