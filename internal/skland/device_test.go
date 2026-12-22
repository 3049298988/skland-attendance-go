package skland

import "testing"

// TestFetchDeviceID 验证设备指纹加密链路能真实请求到数美接口并拿到 dId。
// 该测试依赖外网，仅在本地手动运行（go test -run TestFetchDeviceID -v）。
func TestFetchDeviceID(t *testing.T) {
	did, err := fetchDeviceID()
	if err != nil {
		t.Fatalf("获取设备指纹失败: %v", err)
	}
	if len(did) < 2 || did[0] != 'B' {
		t.Fatalf("设备指纹格式异常: %s", did)
	}
	t.Logf("设备指纹: %s", did)
}
