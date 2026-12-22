package notify

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestSendJSON 验证通用 JSON 推送能正确发出请求并携带标题与正文。
func TestSendJSON(t *testing.T) {
	var gotPath, gotBody string
	var gotHeader string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotHeader = r.Header.Get("X-Test")
		buf := make([]byte, 1024)
		n, _ := r.Body.Read(buf)
		gotBody = string(buf[:n])
		w.WriteHeader(200)
		_, _ = w.Write([]byte(`{"code":0}`))
	}))
	defer srv.Close()

	// 注意：json:// 协议会把 host 保留，这里用完整地址。
	target := "json://" + srv.Listener.Addr().String() + "/hook? X-Test=hello&:extra=1"
	n := New([]string{target})
	if err := n.Send(Message{Title: "标题", Body: "正文"}); err != nil {
		t.Fatalf("发送失败: %v", err)
	}
	if gotPath != "/hook" {
		t.Fatalf("路径错误: %s", gotPath)
	}
	if gotHeader != "hello" {
		t.Fatalf("自定义请求头错误: %s", gotHeader)
	}
	if gotBody == "" {
		t.Fatalf("请求体为空")
	}
	t.Logf("body=%s", gotBody)
}
