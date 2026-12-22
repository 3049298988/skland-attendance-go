// Package config 负责读取运行配置。
//
// 配置来源优先级：命令行指定 > 进程环境变量 > 当前目录下的 .env 文件。
// 环境变量名与原 TypeScript 版本保持一致，方便老用户平滑迁移。
package config

import (
	"bufio"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Config 汇总一次签到运行所需的全部配置。
type Config struct {
	// Tokens 森空岛凭据列表（对应环境变量 SKLAND_TOKENS，逗号分隔）。
	Tokens []string
	// NotificationURLs 推送通知 URL 列表（对应 SKLAND_NOTIFICATION_URLS，逗号分隔）。
	NotificationURLs []string
	// MaxRetries 单个角色签到失败时的最大重试次数（对应 SKLAND_MAX_RETRIES，默认 3）。
	MaxRetries int
	// Anonymous 是否隐藏角色名（对应 SKLAND_ANONYMOUS，设置任意非空值即开启）。
	Anonymous bool
	// DataDir 本地签到状态持久化目录（对应 SKLAND_DATA_DIR，默认 .data）。
	DataDir string
	// DisableKV 是否禁用持久化（对应 DISABLE_KV，设置任意非空值即禁用）。
	DisableKV bool
}

// Load 读取配置：先加载 .env 文件（不覆盖已有环境变量），再从环境变量读取。
// envFile 为空时，优先读取可执行文件所在目录的 .env（与向导保存位置一致），
// 若不存在再回退到当前目录的 .env。
func Load(envFile string) *Config {
	if envFile == "" {
		envFile = defaultEnvFile()
	}
	loadDotEnv(envFile)

	return &Config{
		Tokens:           splitByComma(os.Getenv("SKLAND_TOKENS")),
		NotificationURLs: splitByComma(os.Getenv("SKLAND_NOTIFICATION_URLS")),
		MaxRetries:       parseIntDefault(os.Getenv("SKLAND_MAX_RETRIES"), 3),
		Anonymous:        parseBoolEnv(os.Getenv("SKLAND_ANONYMOUS")),
		DataDir:          stringDefault(os.Getenv("SKLAND_DATA_DIR"), ".data"),
		DisableKV:        parseBoolEnv(os.Getenv("DISABLE_KV")),
	}
}

// parseBoolEnv 解析布尔型环境变量：true/1/yes/on 视为开启，
// false/0/no/off/空 视为关闭，其余非空值也视为开启（兼容"设任意值即开启"的老习惯）。
func parseBoolEnv(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "", "false", "0", "no", "off":
		return false
	default:
		return true
	}
}

// defaultEnvFile 返回默认的 .env 路径：优先可执行文件所在目录，其次当前目录。
func defaultEnvFile() string {
	if exe, err := os.Executable(); err == nil {
		if resolved, err := filepath.EvalSymlinks(exe); err == nil {
			exe = resolved
		}
		p := filepath.Join(filepath.Dir(exe), ".env")
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return ".env"
}

// loadDotEnv 解析 .env 文件并写入进程环境变量（已存在的环境变量不覆盖）。
// 支持 # 注释、空行、KEY=VALUE、值两侧的引号。
func loadDotEnv(path string) {
	f, err := os.Open(path)
	if err != nil {
		return // 文件不存在时静默跳过
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		// 去掉行内注释（仅当 # 前有空格时，避免误伤值中的 #）。
		if i := strings.Index(line, " #"); i >= 0 {
			line = strings.TrimSpace(line[:i])
		}
		eq := strings.Index(line, "=")
		if eq < 0 {
			continue
		}
		key := strings.TrimSpace(line[:eq])
		val := strings.TrimSpace(line[eq+1:])
		// 去掉成对引号。
		if len(val) >= 2 && ((val[0] == '"' && val[len(val)-1] == '"') || (val[0] == '\'' && val[len(val)-1] == '\'')) {
			val = val[1 : len(val)-1]
		}
		if key == "" {
			continue
		}
		// 已存在的真实环境变量优先，不覆盖。
		if _, exists := os.LookupEnv(key); exists {
			continue
		}
		_ = os.Setenv(key, val)
	}
}

// splitByComma 按逗号切分并去掉空白项，空串返回空切片。
func splitByComma(value string) []string {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	parts := strings.Split(value, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func parseIntDefault(value string, def int) int {
	value = strings.TrimSpace(value)
	if value == "" {
		return def
	}
	n, err := strconv.Atoi(value)
	if err != nil {
		return def
	}
	return n
}

func stringDefault(value, def string) string {
	if strings.TrimSpace(value) == "" {
		return def
	}
	return value
}
