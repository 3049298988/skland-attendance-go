package config

import "testing"

// TestParseBoolEnv 验证布尔型环境变量解析：false/0/空 视为关闭，true/1/任意值 视为开启。
// 这是修复「向导生成 SKLAND_ANONYMOUS=false 却被当成开启」的关键点。
func TestParseBoolEnv(t *testing.T) {
	cases := map[string]bool{
		"":      false,
		"false": false,
		"0":     false,
		"no":    false,
		"off":   false,
		"true":  true,
		"1":     true,
		"yes":   true,
		"on":    true,
		"任意":    true,
	}
	for in, want := range cases {
		if got := parseBoolEnv(in); got != want {
			t.Errorf("parseBoolEnv(%q) = %v, 期望 %v", in, got, want)
		}
	}
}
