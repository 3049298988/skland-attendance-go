// Package notify 实现多平台推送通知，是对上游 statocysts
// （https://github.com/octoplorer/statocysts）通知库的 Go 语言重写。
//
// 支持的 URL 协议（与 statocysts 0.13 对齐）：
//
//	bark://deviceKey@host/...
//	server-chan://...   或 serverchan://...
//	lark://token@webhook?domain=feishu
//	telegram://botToken@bot/chatId
//	slack://...
//	discord://webhookId@webhook/token
//	qqbot://appId@user或group/openid
//	json://...  jsons://...
package notify

import (
	"fmt"
	"net/url"
	"strings"
)

// Message 一条待发送的通知。
type Message struct {
	Title string
	Body  string
}

// Notifier 负责把消息分发到多个目标 URL。
type Notifier struct {
	urls []string
}

// New 创建通知器。
func New(urls []string) *Notifier {
	return &Notifier{urls: urls}
}

// Send 并发向所有目标发送通知，返回聚合错误（若有）。
func (n *Notifier) Send(msg Message) error {
	if len(n.urls) == 0 {
		return nil
	}
	type result struct {
		target string
		err    error
	}
	ch := make(chan result, len(n.urls))
	for _, target := range n.urls {
		go func(t string) {
			ch <- result{target: t, err: sendOne(t, msg)}
		}(target)
	}
	var failures []string
	for range n.urls {
		r := <-ch
		if r.err != nil {
			failures = append(failures, fmt.Sprintf("%s: %v", r.target, r.err))
		}
	}
	if len(failures) > 0 {
		return fmt.Errorf("部分通知发送失败: %s", strings.Join(failures, "; "))
	}
	return nil
}

// sendOne 根据 URL 协议分发到对应发送实现。
func sendOne(target string, msg Message) error {
	u, err := url.Parse(target)
	if err != nil {
		return fmt.Errorf("无效的通知 URL: %w", err)
	}
	switch u.Scheme {
	case "bark":
		return sendBark(u, msg)
	case "server-chan", "serverchan":
		return sendServerChan(u, msg)
	case "lark":
		return sendLark(u, msg)
	case "telegram":
		return sendTelegram(u, msg)
	case "slack":
		return sendSlack(u, msg)
	case "discord":
		return sendDiscord(u, msg)
	case "qqbot":
		return sendQQBot(u, msg)
	case "json":
		return sendJSON(u, msg, "http")
	case "jsons":
		return sendJSON(u, msg, "https")
	default:
		return fmt.Errorf("不支持的通知协议: %s", u.Scheme)
	}
}
