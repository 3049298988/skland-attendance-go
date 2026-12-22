package skland

import (
	"crypto/hmac"
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/3049298988/skland-attendance-go/internal/netutil"
)

// 固定常量，与上游 skland-kit 一致。
const (
	sklandAppCode      = "4ca99fa6b56cc2ba"
	zonaiBaseURL       = "https://zonai.skland.com"
	hypergryphBaseURL  = "https://as.hypergryph.com"
	serverTimestampGap = 2 * time.Second // 签名时间向前偏移，规避服务端时间校验过严
	userAgent          = "Mozilla/5.0 (Linux; Android 12; SM-A5560 Build/V417IR; wv) AppleWebKit/537.36 (KHTML, like Gecko) Version/4.0 Chrome/101.0.4951.61 Safari/537.36; SKLand/1.52.1"
)

// Client 是森空岛 API 客户端，持有一次登录会话所需的凭据。
type Client struct {
	http     *http.Client
	did      string // 设备指纹
	oauthTok string // 森空岛访问 token（签名密钥）
	cred     string // 森空岛应用授权凭证
	userID   string
}

// NewClient 创建一个新的客户端，并预先获取设备指纹。
func NewClient() (*Client, error) {
	did, err := fetchDeviceID()
	if err != nil {
		return nil, fmt.Errorf("获取设备指纹失败: %w", err)
	}
	return &Client{
		http: netutil.NewHTTPClient(30 * time.Second),
		did:  did,
	}, nil
}

// sign 为一次 zonai 请求生成签名头。
// raw = path + query + body + timestamp + compactJSON(签名头)，sign = md5(hmacSHA256(token, raw))。
func (c *Client) sign(path, query string, body []byte) (map[string]string, error) {
	if c.cred == "" {
		return nil, fmt.Errorf("森空岛 cred 未获取")
	}
	if c.oauthTok == "" {
		return nil, fmt.Errorf("森空岛 token 未设置")
	}
	timestamp := strconv.FormatInt((time.Now().UnixMilli()-serverTimestampGap.Milliseconds())/1000, 10)
	// 注意：签名头 JSON 的字段顺序必须与上游 skland-kit 完全一致：
	// {platform, timestamp, dId, vName}。JS 的 JSON.stringify 保留插入顺序，
	// 而 Go 的 map 序列化会按 key 字母排序（dId 会跑到最前），导致签名不一致、
	// 服务器返回 code=10000「请求异常」。因此这里用固定顺序的 struct 保证字节序一致。
	signHeaders := struct {
		Platform  string `json:"platform"`
		Timestamp string `json:"timestamp"`
		DId       string `json:"dId"`
		VName     string `json:"vName"`
	}{
		Platform:  "3",
		Timestamp: timestamp,
		DId:       c.did,
		VName:     "1.0.0",
	}
	signHeadersJSON, _ := json.Marshal(signHeaders)

	bodyStr := ""
	if body != nil {
		bodyStr = string(body)
	}
	raw := path + query + bodyStr + timestamp + string(signHeadersJSON)

	mac := hmac.New(sha256.New, []byte(c.oauthTok))
	mac.Write([]byte(raw))
	hmacHex := hex.EncodeToString(mac.Sum(nil))
	sum := md5.Sum([]byte(hmacHex))
	sign := hex.EncodeToString(sum[:])

	return map[string]string{
		"user-agent":       userAgent,
		"accept-encoding":  "gzip",
		"connection":       "close",
		"x-requested-with": "com.hypergryph.skland",
		"platform":         signHeaders.Platform,
		"timestamp":        timestamp,
		"dId":              c.did,
		"vName":            signHeaders.VName,
		"sign":             sign,
		"cred":             c.cred,
	}, nil
}

// get 发起带签名的 GET 请求，返回解析后的 zonai 响应。
func (c *Client) get(path string, query url.Values) (*zonaiResponse, error) {
	q := ""
	if query != nil {
		q = query.Encode()
	}
	headers, err := c.sign(path, q, nil)
	if err != nil {
		return nil, err
	}
	fullURL := zonaiBaseURL + path
	if q != "" {
		fullURL += "?" + q
	}
	r, err := c.doRaw(http.MethodGet, fullURL, headers, nil)
	if err != nil {
		return nil, err
	}
	return parseZonai(r)
}

// post 发起带签名的 POST 请求，返回解析后的 zonai 响应。
func (c *Client) post(path string, body interface{}, extraHeaders map[string]string) (*zonaiResponse, error) {
	var bodyBytes []byte
	if body != nil {
		var err error
		bodyBytes, err = json.Marshal(body)
		if err != nil {
			return nil, err
		}
	}
	headers, err := c.sign(path, "", bodyBytes)
	if err != nil {
		return nil, err
	}
	headers["content-type"] = "application/json"
	for k, v := range extraHeaders {
		headers[k] = v
	}
	r, err := c.doRaw(http.MethodPost, zonaiBaseURL+path, headers, bodyBytes)
	if err != nil {
		return nil, err
	}
	return parseZonai(r)
}
