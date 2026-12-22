package skland

import (
	"errors"
	"testing"
	"time"
)

// TestRetryStopsOnAlreadyAttended 验证「今天已签到」这类业务终态错误不会被重试。
// 这是真机上出现「操作失败，剩余重试次数: 3/2/1」刷屏的根因修复点。
func TestRetryStopsOnAlreadyAttended(t *testing.T) {
	calls := 0
	retryCalls := 0
	err := retry(3, time.Millisecond, func() error {
		calls++
		return errAlreadyAttended
	}, func(int) { retryCalls++ })

	if !errors.Is(err, errAlreadyAttended) {
		t.Fatalf("期望返回 errAlreadyAttended，实际: %v", err)
	}
	if calls != 1 {
		t.Fatalf("已签到不应重试，期望只调用 1 次，实际 %d 次", calls)
	}
	if retryCalls != 0 {
		t.Fatalf("已签到不应触发重试回调，实际触发 %d 次", retryCalls)
	}
}

// TestRetryRetriesTransientError 验证普通（可重试）错误仍会按次数重试。
func TestRetryRetriesTransientError(t *testing.T) {
	calls := 0
	err := retry(3, time.Millisecond, func() error {
		calls++
		return errors.New("网络抖动")
	}, func(int) {})

	if err == nil {
		t.Fatal("期望最终返回错误")
	}
	// 首次 + 3 次重试 = 4 次。
	if calls != 4 {
		t.Fatalf("普通错误期望调用 4 次，实际 %d 次", calls)
	}
}

// TestIsAlreadyAttended 验证重复签到的识别逻辑。
func TestIsAlreadyAttended(t *testing.T) {
	cases := []struct {
		code int
		msg  string
		want bool
	}{
		{10001, "请勿重复签到！", true},
		{0, "今天已经签到过了", true},
		{10000, "请求异常", false},
		{0, "OK", false},
	}
	for _, c := range cases {
		if got := isAlreadyAttended(c.code, c.msg); got != c.want {
			t.Errorf("isAlreadyAttended(%d, %q) = %v, 期望 %v", c.code, c.msg, got, c.want)
		}
	}
}
