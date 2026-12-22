// Package config 负责从环境变量读取运行配置，保持与原 TypeScript 版本一致的环境变量名。
package config

import (
	"os"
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

// Load 从进程环境变量读取配置。
func Load() *Config {
	c := &Config{
		Tokens:           splitByComma(os.Getenv("SKLAND_TOKENS")),
		NotificationURLs: splitByComma(os.Getenv("SKLAND_NOTIFICATION_URLS")),
		MaxRetries:       parseIntDefault(os.Getenv("SKLAND_MAX_RETRIES"), 3),
		Anonymous:        os.Getenv("SKLAND_ANONYMOUS") != "",
		DataDir:          stringDefault(os.Getenv("SKLAND_DATA_DIR"), ".data"),
		DisableKV:        os.Getenv("DISABLE_KV") != "",
	}
	return c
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
