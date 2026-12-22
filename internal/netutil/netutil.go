// Package netutil 提供带自定义 DNS 的 HTTP 客户端。
//
// 背景：在 Android（如 MT 管理器 / Termux）等环境里，Go 程序默认的纯 Go DNS 解析器
// 只认 /etc/resolv.conf，而 Android 的 DNS 由 netd 管理、且 /etc/resolv.conf 往往
// 不存在或只读，导致解析失败（报错形如 "lookup xxx on [::1]:53: connection refused"）。
//
// 本包通过自定义 net.Resolver 指定 DNS 服务器，绕开系统 resolv.conf，保证在受限
// 环境里也能正常解析域名。DNS 服务器可通过环境变量 SKLAND_DNS 覆盖（逗号分隔多个）。
package netutil

import (
	"context"
	"net"
	"net/http"
	"os"
	"strings"
	"time"
)

// defaultDNS 是默认使用的公共 DNS 服务器列表（阿里 / 腾讯）。
var defaultDNS = []string{"223.5.5.5:53", "119.29.29.29:53"}

// dnsServers 返回要使用的 DNS 服务器地址（含端口）。
// 优先读环境变量 SKLAND_DNS（如 "223.5.5.5,8.8.8.8"），否则用默认公共 DNS。
func dnsServers() []string {
	raw := strings.TrimSpace(os.Getenv("SKLAND_DNS"))
	if raw == "" {
		return defaultDNS
	}
	var out []string
	for _, s := range strings.Split(raw, ",") {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		if !strings.Contains(s, ":") {
			s += ":53"
		}
		out = append(out, s)
	}
	if len(out) == 0 {
		return defaultDNS
	}
	return out
}

// NewHTTPClient 创建一个使用自定义 DNS 的 HTTP 客户端。
func NewHTTPClient(timeout time.Duration) *http.Client {
	servers := dnsServers()

	// 自定义 Resolver：始终用指定 DNS 服务器解析。
	resolver := &net.Resolver{
		PreferGo: true,
		Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
			d := net.Dialer{Timeout: 5 * time.Second}
			var lastErr error
			for _, srv := range servers {
				conn, err := d.DialContext(ctx, "udp", srv)
				if err == nil {
					return conn, nil
				}
				lastErr = err
			}
			return nil, lastErr
		},
	}

	dialer := &net.Dialer{
		Timeout:  15 * time.Second,
		Resolver: resolver,
	}

	transport := &http.Transport{
		DialContext:           dialer.DialContext,
		TLSClientConfig:       tlsConfig(),
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          100,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   15 * time.Second,
		ExpectContinueTimeout: 1 * time.Second,
	}

	return &http.Client{
		Timeout:   timeout,
		Transport: transport,
	}
}
