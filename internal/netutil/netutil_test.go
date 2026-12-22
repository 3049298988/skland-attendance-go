package netutil

import (
	"context"
	"net"
	"testing"
	"time"
)

// TestCustomResolver 验证自定义 DNS 解析器能解析森空岛域名。
func TestCustomResolver(t *testing.T) {
	client := NewHTTPClient(10 * time.Second)
	_ = client
	// 直接用相同的 Resolver 逻辑解析域名。
	resolver := &net.Resolver{
		PreferGo: true,
		Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
			d := net.Dialer{Timeout: 5 * time.Second}
			return d.DialContext(ctx, "udp", "223.5.5.5:53")
		},
	}
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	ips, err := resolver.LookupHost(ctx, "fp-it.portal101.cn")
	if err != nil {
		t.Fatalf("自定义 DNS 解析失败: %v", err)
	}
	if len(ips) == 0 {
		t.Fatalf("解析结果为空")
	}
	t.Logf("解析成功: %v", ips)
}
