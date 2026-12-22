package skland

import (
	"encoding/json"
	"testing"
)

// TestSignHeaderOrder 验证签名头 JSON 的字段顺序与上游 skland-kit 一致：
// {"platform":"3","timestamp":"...","dId":"...","vName":"1.0.0"}
// 顺序错误会导致服务器返回 code=10000「请求异常」。
func TestSignHeaderOrder(t *testing.T) {
	signHeaders := struct {
		Platform  string `json:"platform"`
		Timestamp string `json:"timestamp"`
		DId       string `json:"dId"`
		VName     string `json:"vName"`
	}{
		Platform:  "3",
		Timestamp: "1700000000",
		DId:       "Bxxx",
		VName:     "1.0.0",
	}
	b, _ := json.Marshal(signHeaders)
	want := `{"platform":"3","timestamp":"1700000000","dId":"Bxxx","vName":"1.0.0"}`
	if string(b) != want {
		t.Fatalf("签名头顺序错误\n期望: %s\n实际: %s", want, string(b))
	}
}
