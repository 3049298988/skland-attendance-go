package notify

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/3049298988/skland-attendance-go/internal/netutil"
)

// httpClient 全局 HTTP 客户端（使用自定义 DNS，兼容 Android 等受限环境）。
var httpClient = netutil.NewHTTPClient(30 * time.Second)

// postJSON 发送 JSON POST 请求并检查响应状态。
func postJSON(endpoint string, headers map[string]string, body interface{}) error {
	b, err := json.Marshal(body)
	if err != nil {
		return err
	}
	req, err := http.NewRequest(http.MethodPost, endpoint, bytes.NewReader(b))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(raw))
	}
	return nil
}

// withProtocol 将 URL 的协议替换为指定协议。
func withProtocol(u *url.URL, proto string) string {
	cp := *u
	cp.Scheme = proto
	return cp.String()
}

// barkKeys 从 Bark URL 中解析 device key：优先用户名位置，其次路径。
func barkKeys(u *url.URL) []string {
	var keys []string
	if name := u.User.Username(); name != "" {
		keys = append(keys, name)
	}
	for _, k := range strings.Split(strings.Trim(u.Path, "/"), "/") {
		if k != "" {
			keys = append(keys, k)
		}
	}
	return keys
}

// sendBark 发送 Bark 推送。
// 支持两种写法：
//
//	bark://deviceKey@host        （key 在用户名位置，向导生成的就是这种）
//	bark://host/deviceKey        （key 在路径里，兼容 statocysts 风格）
//
// 实际请求 https://host/push。
func sendBark(u *url.URL, msg Message) error {
	if u.Host == "" {
		return fmt.Errorf("Bark 缺少 host")
	}
	keys := barkKeys(u)
	if len(keys) == 0 {
		return fmt.Errorf("Bark 缺少 device key（形如 bark://你的Key@api.day.app）")
	}
	base := *u
	base.Path = ""
	base.RawQuery = ""
	base.User = nil
	endpoint := withProtocol(&base, "https") + "/push"

	body := map[string]interface{}{
		"device_keys": keys,
	}
	if msg.Body != "" {
		body["title"] = msg.Title
		body["markdown"] = msg.Body
	} else {
		body["markdown"] = msg.Title
	}
	return postJSON(endpoint, nil, body)
}

// sendServerChan 发送 Server 酱推送（v3 或 turbo）。
func sendServerChan(u *url.URL, msg Message) error {
	version := u.Host
	if version != "v3" && version != "turbo" {
		return fmt.Errorf("Server 酱 host 必须为 v3 或 turbo，实际为 %s", version)
	}
	body := map[string]interface{}{"title": msg.Title}
	if msg.Body != "" {
		body["desp"] = msg.Body
	}
	var endpoint string
	if version == "v3" {
		uid := u.User.Username()
		sendKey, _ := u.User.Password()
		if uid == "" || sendKey == "" {
			return fmt.Errorf("Server 酱 v3 需要 UID 与 SendKey")
		}
		endpoint = fmt.Sprintf("https://%s.push.ft07.com/send/%s.send", uid, sendKey)
		var tags []string
		for k, vs := range u.Query() {
			switch k {
			case "tags":
				tags = append(tags, vs...)
			case "short":
				body["short"] = vs[0]
			}
		}
		if len(tags) > 0 {
			body["tags"] = strings.Join(tags, "|")
		}
	} else {
		sendKey, _ := u.User.Password()
		if sendKey == "" {
			return fmt.Errorf("Server 酱 Turbo 需要 SendKey")
		}
		endpoint = fmt.Sprintf("https://sctapi.ftqq.com/%s.send", sendKey)
		for k, vs := range u.Query() {
			switch k {
			case "short":
				body["short"] = vs[0]
			case "noip":
				if vs[0] == "1" || vs[0] == "true" {
					body["noip"] = 1
				} else {
					body["noip"] = 0
				}
			case "channel":
				body["channel"] = vs[0]
			case "openid":
				body["openid"] = vs[0]
			}
		}
	}
	return postJSON(endpoint, nil, body)
}

// sendLark 发送飞书 / Lark 群机器人消息。
// 格式：lark://token@webhook?domain=feishu（可带 secret 作为密码）。
func sendLark(u *url.URL, msg Message) error {
	if u.Host != "webhook" {
		return fmt.Errorf("Lark URL 无效，host 必须为 webhook")
	}
	token := u.User.Username()
	if token == "" {
		return fmt.Errorf("Lark 缺少 webhook token")
	}
	secret, _ := u.User.Password()
	baseURL := "https://open.larksuite.com"
	if u.Query().Get("domain") == "feishu" {
		baseURL = "https://open.feishu.cn"
	}
	endpoint := fmt.Sprintf("%s/open-apis/bot/v2/hook/%s", baseURL, token)

	var body map[string]interface{}
	if msg.Body != "" {
		body = map[string]interface{}{
			"msg_type": "interactive",
			"card": map[string]interface{}{
				"header": map[string]interface{}{
					"title": map[string]interface{}{"tag": "plain_text", "content": msg.Title},
				},
				"elements": []map[string]interface{}{
					{"tag": "markdown", "content": msg.Body},
				},
			},
		}
	} else {
		body = map[string]interface{}{
			"msg_type": "text",
			"content":  map[string]interface{}{"text": msg.Title},
		}
	}
	if secret != "" {
		ts := strconv.FormatInt(time.Now().Unix(), 10)
		body["timestamp"] = ts
		body["sign"] = larkSign(ts, secret)
	}
	return postJSON(endpoint, nil, body)
}

// larkSign 计算飞书签名：base64(HMAC-SHA256(key="timestamp\nsecret", data=""))。
func larkSign(timestamp, secret string) string {
	key := timestamp + "\n" + secret
	mac := hmac.New(sha256.New, []byte(key))
	mac.Write([]byte{})
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

// sendTelegram 发送 Telegram 消息。
// 格式：telegram://botToken@bot/chatId
func sendTelegram(u *url.URL, msg Message) error {
	if u.Host != "bot" {
		return fmt.Errorf("Telegram URL 无效，host 必须为 bot")
	}
	botToken := u.User.Username()
	botSecret, _ := u.User.Password()
	if botToken == "" {
		return fmt.Errorf("Telegram 缺少 bot token")
	}
	pathSeg := strings.Trim(u.Path, "/")
	if pathSeg == "" {
		return fmt.Errorf("Telegram 缺少 chat id")
	}
	chatID := pathSeg
	if i := strings.Index(chatID, ":"); i >= 0 {
		chatID = chatID[:i]
	}
	fullToken := botToken
	if botSecret != "" {
		fullToken = botToken + ":" + botSecret
	}
	endpoint := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", fullToken)

	text := msg.Title
	if msg.Body != "" {
		text = "*" + msg.Title + "*\n\n" + msg.Body
	}
	body := map[string]interface{}{
		"chat_id": chatID,
		"text":    text,
	}
	return postJSON(endpoint, nil, body)
}

// sendSlack 发送 Slack 消息（webhook 或 bot）。
func sendSlack(u *url.URL, msg Message) error {
	if u.Host != "bot" && u.Host != "webhook" {
		return fmt.Errorf("Slack URL 无效: %s", u.String())
	}
	body := map[string]interface{}{}
	if msg.Body != "" {
		body["blocks"] = []map[string]interface{}{
			{"type": "header", "text": map[string]interface{}{"type": "plain_text", "text": msg.Title}},
			{"type": "section", "text": map[string]interface{}{"type": "mrkdwn", "text": msg.Body}},
		}
		body["text"] = msg.Title
	} else {
		body["text"] = msg.Title
	}

	var endpoint string
	headers := map[string]string{}
	if u.Host == "bot" {
		channel := u.User.Username()
		token, _ := u.User.Password()
		if channel == "" || token == "" {
			return fmt.Errorf("Slack bot 需要 channel 与 token")
		}
		endpoint = "https://slack.com/api/chat.postMessage"
		if u.RawQuery != "" {
			endpoint += "?" + u.RawQuery
		}
		headers["Authorization"] = "Bearer " + token
		body["channel"] = channel
	} else {
		endpoint = "https://hooks.slack.com/services/" + strings.TrimPrefix(u.Path, "/")
		if u.RawQuery != "" {
			endpoint += "?" + u.RawQuery
		}
	}
	return postJSON(endpoint, headers, body)
}

// sendDiscord 发送 Discord webhook 消息。
// 格式：discord://webhookId@webhook/token
func sendDiscord(u *url.URL, msg Message) error {
	if u.Host != "webhook" {
		return fmt.Errorf("Discord URL 无效")
	}
	webhookID := u.User.Username()
	webhookToken, _ := u.User.Password()
	if webhookID == "" || webhookToken == "" {
		return fmt.Errorf("Discord 需要 webhook id 与 token")
	}
	endpoint := fmt.Sprintf("https://discord.com/api/webhooks/%s/%s", webhookID, webhookToken)
	content := msg.Title
	if msg.Body != "" {
		content = "## " + msg.Title + "\n\n" + msg.Body
	}
	return postJSON(endpoint, nil, map[string]interface{}{"content": content})
}

// sendQQBot 发送 QQ 机器人消息。
// 格式：qqbot://appId@user或group/openid（密码为 client secret）
func sendQQBot(u *url.URL, msg Message) error {
	chatType := u.Host
	if chatType != "user" && chatType != "group" {
		return fmt.Errorf("qqbot URL host 必须为 user 或 group")
	}
	appID := u.User.Username()
	clientSecret, _ := u.User.Password()
	if appID == "" || clientSecret == "" {
		return fmt.Errorf("qqbot 需要 appId 与 client secret")
	}
	openid := strings.Trim(u.Path, "/")
	if openid == "" {
		return fmt.Errorf("qqbot 缺少 openid")
	}
	accessToken, err := qqAccessToken(appID, clientSecret)
	if err != nil {
		return err
	}
	var body map[string]interface{}
	if msg.Body != "" {
		body = map[string]interface{}{
			"msg_type": 2,
			"markdown": map[string]interface{}{"content": "# " + msg.Title + "\n\n" + msg.Body},
		}
	} else {
		body = map[string]interface{}{"msg_type": 0, "content": msg.Title}
	}
	var apiPath string
	if chatType == "user" {
		apiPath = fmt.Sprintf("https://api.bot.qq.com/v2/users/%s/messages", openid)
	} else {
		apiPath = fmt.Sprintf("https://api.bot.qq.com/v2/groups/%s/messages", openid)
	}
	return postJSON(apiPath, map[string]string{"Authorization": "QQBot " + accessToken}, body)
}

// qqAccessToken 获取 QQ 机器人 access token。
func qqAccessToken(appID, clientSecret string) (string, error) {
	body, _ := json.Marshal(map[string]interface{}{"appId": appID, "clientSecret": clientSecret})
	req, err := http.NewRequest(http.MethodPost, "https://bots.qq.com/app/getAppAccessToken", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	var res struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.Unmarshal(raw, &res); err != nil {
		return "", fmt.Errorf("解析 QQ access token 失败: %s", string(raw))
	}
	if res.AccessToken == "" {
		return "", fmt.Errorf("获取 QQ access token 失败: %s", string(raw))
	}
	return res.AccessToken, nil
}

// sendJSON 发送通用 JSON 推送。
// 查询参数以空格开头表示请求头（如 " Authorization"），以冒号开头表示 body 字段（如 ":key"）。
func sendJSON(u *url.URL, msg Message, defaultProtocol string) error {
	body := map[string]interface{}{"title": msg.Title}
	if msg.Body != "" {
		body["body"] = msg.Body
	}
	headers := map[string]string{}
	q := u.Query()
	for k, vs := range q {
		if strings.HasPrefix(k, " ") {
			headers[strings.TrimPrefix(k, " ")] = vs[0]
			q.Del(k)
		} else if strings.HasPrefix(k, ":") {
			body[strings.TrimPrefix(k, ":")] = vs[0]
			q.Del(k)
		}
	}
	u.RawQuery = q.Encode()
	endpoint := withProtocol(u, defaultProtocol)
	return postJSON(endpoint, headers, body)
}
