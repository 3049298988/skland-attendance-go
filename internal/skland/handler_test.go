package skland

import "testing"

// TestHandlerRegistry 验证内置游戏处理器已注册，扩展点可用。
func TestHandlerRegistry(t *testing.T) {
	for _, id := range []int{1, 3} {
		if _, ok := attendanceHandlers[id]; !ok {
			t.Errorf("gameId %d 的处理器未注册", id)
		}
	}
}

// TestDoAttendUnknownGame 验证未知游戏返回错误而非 panic。
func TestDoAttendUnknownGame(t *testing.T) {
	res, err := doAttend(nil, BindingPlayer{GameID: 999})
	if err != nil {
		t.Fatalf("未知游戏不应返回 err，实际: %v", err)
	}
	if !res.hasError {
		t.Fatal("未知游戏应标记为错误")
	}
}

// TestEndfieldValidateNoRole 验证终末地无角色时跳过（不算错误）。
func TestEndfieldValidateNoRole(t *testing.T) {
	if reason := endfieldHandler.Validate(BindingPlayer{}); reason == "" {
		t.Fatal("终末地无角色时应返回跳过原因")
	}
	if reason := endfieldHandler.Validate(BindingPlayer{DefaultRole: &EndfieldRole{}}); reason != "" {
		t.Fatalf("终末地有角色时不应跳过，实际: %q", reason)
	}
}
