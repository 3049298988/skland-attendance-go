package notify

import (
	"net/url"
	"testing"
)

// TestBarkKeys 验证 bark://key@host 与 bark://host/key 两种写法的 device key 解析。
func TestBarkKeys(t *testing.T) {
	cases := []struct {
		raw  string
		want []string
	}{
		{"bark://myKey@api.day.app", []string{"myKey"}},
		{"bark://api.day.app/myKey", []string{"myKey"}},
		{"bark://api.day.app/key1/key2", []string{"key1", "key2"}},
	}
	for _, c := range cases {
		u, err := url.Parse(c.raw)
		if err != nil {
			t.Fatalf("解析失败 %s: %v", c.raw, err)
		}
		got := barkKeys(u)
		if len(got) != len(c.want) {
			t.Fatalf("%s: 期望 %v，实际 %v", c.raw, c.want, got)
		}
		for i := range got {
			if got[i] != c.want[i] {
				t.Fatalf("%s: 期望 %v，实际 %v", c.raw, c.want, got)
			}
		}
	}
}
