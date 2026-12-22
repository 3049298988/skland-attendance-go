package skland

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
)

// errAlreadyAttended 表示「今天已经签到过」这一业务终态。
// 它不是真正的错误，调用方应把它当作「已签到」处理，且绝不能重试。
var errAlreadyAttended = errors.New("今天已经签到过了")

// parseOAuthToken 从用户粘贴的 token 中提取真正的凭据。
// 用户可能直接粘贴 https://web-api.skland.com/account/info/hg 的 JSON，此时取 data.content。
func parseOAuthToken(input string) string {
	var parsed struct {
		Data struct {
			Content string `json:"content"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(input), &parsed); err == nil && parsed.Data.Content != "" {
		return parsed.Data.Content
	}
	return input
}

// grantAuthorizeCode 用鹰角通行证 token 换取一次性 OAuth 授权码。
func (c *Client) grantAuthorizeCode(token string) (string, error) {
	body, _ := json.Marshal(map[string]interface{}{
		"appCode": sklandAppCode,
		"token":   parseOAuthToken(token),
		"type":    0,
	})
	headers := map[string]string{
		"user-agent":       userAgent,
		"dId":              c.did,
		"x-requested-with": "com.hypergryph.skland",
		"content-type":     "application/json",
	}
	r, err := c.doRaw(http.MethodPost, hypergryphBaseURL+"/user/oauth2/v2/grant", headers, body)
	if err != nil {
		return "", err
	}
	// 鹰角接口成功判断：status == 0 且 msg == "OK"。
	var wrap struct {
		Status *int   `json:"status"`
		Msg    string `json:"msg"`
		Data   struct {
			Code string `json:"code"`
		} `json:"data"`
	}
	if err := json.Unmarshal(r.body, &wrap); err != nil {
		return "", fmt.Errorf("解析 OAuth 响应失败: %w", err)
	}
	if wrap.Status == nil || *wrap.Status != 0 || wrap.Msg != "OK" {
		return "", fmt.Errorf("OAuth 授权码获取失败: %s", string(r.body))
	}
	return wrap.Data.Code, nil
}

// signIn 用 OAuth 授权码换取森空岛 cred 与 token，并保存到客户端。
func (c *Client) signIn(authorizeCode string) error {
	body, _ := json.Marshal(map[string]interface{}{
		"code": authorizeCode,
		"kind": 1,
	})
	headers := map[string]string{
		"content-type": "application/json",
		"user-agent":   "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/129.0.0.0 Safari/537.36",
		"referer":      "https://www.skland.com/",
		"origin":       "https://www.skland.com",
		"dId":          c.did,
		"platform":     "3",
		"timestamp":    fmt.Sprintf("%d", nowUnix()),
		"vName":        "1.0.0",
	}
	r, err := c.doRaw(http.MethodPost, zonaiBaseURL+"/web/v1/user/auth/generate_cred_by_code", headers, body)
	if err != nil {
		return err
	}
	ar, err := parseZonai(r)
	if err != nil {
		return err
	}
	if ar.Code != 0 {
		return fmt.Errorf("换取凭据失败 (code=%d): %s", ar.Code, ar.Message)
	}
	var data struct {
		Token  string `json:"token"`
		Cred   string `json:"cred"`
		UserID string `json:"userId"`
	}
	if err := json.Unmarshal(ar.Data, &data); err != nil {
		return fmt.Errorf("解析凭据失败: %w", err)
	}
	c.oauthTok = data.Token
	c.cred = data.Cred
	c.userID = data.UserID
	return nil
}

// getBinding 查询账号绑定的游戏角色列表。
func (c *Client) getBinding() ([]BindingGroup, error) {
	ar, err := c.get("/api/v1/game/player/binding", nil)
	if err != nil {
		return nil, err
	}
	if ar.Code != 0 {
		if ar.Message == "用户未登录" {
			return nil, fmt.Errorf("登录已过期（用户未登录），请重新获取 token")
		}
		return nil, fmt.Errorf("获取绑定信息失败 (code=%d): %s", ar.Code, ar.Message)
	}
	var data struct {
		List []BindingGroup `json:"list"`
	}
	if err := json.Unmarshal(ar.Data, &data); err != nil {
		return nil, fmt.Errorf("解析绑定信息失败: %w", err)
	}
	return data.List, nil
}

// getArknightsStatus 查询明日方舟签到状态。
func (c *Client) getArknightsStatus(gameID int, uid string) (*ArknightsAttendanceStatus, error) {
	q := url.Values{}
	q.Set("uid", uid)
	q.Set("gameId", fmt.Sprintf("%d", gameID))
	ar, err := c.get("/api/v1/game/attendance", q)
	if err != nil {
		return nil, err
	}
	if ar.Code != 0 {
		return nil, fmt.Errorf("获取签到状态失败 (code=%d): %s", ar.Code, ar.Message)
	}
	var st ArknightsAttendanceStatus
	if err := json.Unmarshal(ar.Data, &st); err != nil {
		return nil, err
	}
	return &st, nil
}

// attendArknights 执行明日方舟签到。
func (c *Client) attendArknights(gameID int, uid string) (*ArknightsAttendanceData, error) {
	ar, err := c.post("/api/v1/game/attendance", map[string]interface{}{
		"gameId": gameID,
		"uid":    uid,
	}, nil)
	if err != nil {
		return nil, err
	}
	if ar.Code != 0 {
		if isAlreadyAttended(ar.Code, ar.Message) {
			return nil, errAlreadyAttended
		}
		return nil, fmt.Errorf("签到失败 (code=%d): %s", ar.Code, ar.Message)
	}
	var data ArknightsAttendanceData
	if err := json.Unmarshal(ar.Data, &data); err != nil {
		return nil, err
	}
	return &data, nil
}

// getEndfieldStatus 查询终末地签到状态。
// 注意：终末地接口在「今天已签到」时可能直接返回 code=10001「请勿重复签到」，
// 此时应视为已签到（返回 errAlreadyAttended），而非真正的错误，更不能重试。
func (c *Client) getEndfieldStatus(gameID int, roleID, serverID string) (*EndfieldAttendanceStatus, error) {
	extra := map[string]string{
		"content-type": "application/json",
		"sk-game-role": fmt.Sprintf("%d_%s_%s", gameID, roleID, serverID),
	}
	ar, err := c.post("/api/v1/game/endfield/attendance", nil, extra)
	if err != nil {
		return nil, err
	}
	if ar.Code != 0 {
		if isAlreadyAttended(ar.Code, ar.Message) {
			return nil, errAlreadyAttended
		}
		return nil, fmt.Errorf("获取终末地签到状态失败 (code=%d): %s", ar.Code, ar.Message)
	}
	var st EndfieldAttendanceStatus
	if err := json.Unmarshal(ar.Data, &st); err != nil {
		return nil, err
	}
	return &st, nil
}

// attendEndfield 执行终末地签到（请求体为空，通过 sk-game-role 头指定角色）。
func (c *Client) attendEndfield(gameID int, roleID, serverID string) (*EndfieldAttendanceData, error) {
	extra := map[string]string{
		"content-type": "application/json",
		"sk-game-role": fmt.Sprintf("%d_%s_%s", gameID, roleID, serverID),
		"referer":      "https://game.skland.com/",
		"origin":       "https://game.skland.com/",
	}
	ar, err := c.post("/api/v1/game/endfield/attendance", nil, extra)
	if err != nil {
		return nil, err
	}
	if ar.Code != 0 {
		if isAlreadyAttended(ar.Code, ar.Message) {
			return nil, errAlreadyAttended
		}
		return nil, fmt.Errorf("终末地签到失败 (code=%d): %s", ar.Code, ar.Message)
	}
	var data EndfieldAttendanceData
	if err := json.Unmarshal(ar.Data, &data); err != nil {
		return nil, err
	}
	return &data, nil
}

// isAlreadyAttended 判断响应码/文案是否表示「今天已经签到过」。
// 森空岛不同接口对重复签到的返回不完全一致，这里统一兜底识别。
func isAlreadyAttended(code int, message string) bool {
	if code == 10001 { // 终末地：请勿重复签到
		return true
	}
	return containsAny(message, "重复签到", "已经签到", "已签到")
}
