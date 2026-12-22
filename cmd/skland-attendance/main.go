// Command skland-attendance 是森空岛（明日方舟 / 终末地）每日签到的 Go 单文件实现。
//
// 用法（傻瓜模式，全部通过环境变量配置）：
//
//	SKLAND_TOKENS=token1,token2 \
//	SKLAND_NOTIFICATION_URLS=bark://... \
//	./skland-attendance
//
// 退出码：0 表示全部成功（含今天已签到跳过），1 表示存在失败。
package main

import (
	"fmt"
	"os"

	"github.com/3049298988/skland-attendance-go/internal/config"
	"github.com/3049298988/skland-attendance-go/internal/notify"
	"github.com/3049298988/skland-attendance-go/internal/skland"
	"github.com/3049298988/skland-attendance-go/internal/store"
)

func main() {
	os.Exit(run())
}

func run() int {
	cfg := config.Load()

	fmt.Println("🚀 森空岛每日签到（Go 版）")

	if len(cfg.Tokens) == 0 {
		fmt.Println("⚠️  未配置 SKLAND_TOKENS，跳过签到")
		return 0
	}

	// 初始化持久化存储（除非显式禁用）。
	var st skland.Store
	if !cfg.DisableKV {
		fs, err := store.NewFileStore(cfg.DataDir + "/kv")
		if err != nil {
			fmt.Fprintf(os.Stderr, "❌ 初始化本地存储失败: %v\n", err)
			return 1
		}
		st = fs
	}

	// 初始化通知与消息收集。
	notifier := notify.New(cfg.NotificationURLs)
	collector := notify.NewCollector(notifier)

	fmt.Printf("📋 账号数量: %d\n", len(cfg.Tokens))
	if len(cfg.NotificationURLs) > 0 {
		fmt.Printf("🔔 通知渠道数量: %d\n", len(cfg.NotificationURLs))
	}

	result := skland.Run(skland.RunOptions{
		Tokens:     cfg.Tokens,
		MaxRetries: cfg.MaxRetries,
		Anonymous:  cfg.Anonymous,
		Store:      st,
		Logger:     collector,
	})

	// 推送通知（仅在有成功或失败时）。
	if result.Accounts.Successful > 0 || result.Accounts.Failed > 0 {
		if err := collector.Push(); err != nil {
			fmt.Fprintf(os.Stderr, "❌ 推送通知失败: %v\n", err)
		}
	}

	if result.HasFailed {
		fmt.Println("\n❌ 存在签到失败的账号")
		return 1
	}
	fmt.Println("\n✅ 全部完成")
	return 0
}
