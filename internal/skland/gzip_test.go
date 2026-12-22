package skland

import (
	"bytes"
	"compress/gzip"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/3049298988/skland-attendance-go/internal/netutil"
)

// TestDoRawGzip 验证当服务器返回 gzip 压缩响应时，doRaw 能正确解压。
func TestDoRawGzip(t *testing.T) {
	payload := `{"code":0,"message":"","data":{"list":[]}}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var buf bytes.Buffer
		gz := gzip.NewWriter(&buf)
		_, _ = gz.Write([]byte(payload))
		_ = gz.Close()
		w.Header().Set("Content-Encoding", "gzip")
		w.WriteHeader(200)
		_, _ = w.Write(buf.Bytes())
	}))
	defer srv.Close()

	c := &Client{http: netutil.NewHTTPClient(10 * time.Second)}
	r, err := c.doRaw(http.MethodGet, srv.URL, map[string]string{"accept-encoding": "gzip"}, nil)
	if err != nil {
		t.Fatalf("doRaw 失败: %v", err)
	}
	if string(r.body) != payload {
		t.Fatalf("解压后内容不符\n期望: %s\n实际: %s", payload, string(r.body))
	}
	// 再验证能正常解析为 zonai 响应。
	ar, err := parseZonai(r)
	if err != nil {
		t.Fatalf("解析失败: %v", err)
	}
	if ar.Code != 0 {
		t.Fatalf("code 应为 0，实际 %d", ar.Code)
	}
}
