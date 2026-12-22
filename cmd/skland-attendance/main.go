// Command skland-attendance 是森空岛（明日方舟 / 终末地）每日签到的 Go 单文件实现。
//
// 傻瓜式用法（推荐）：
//
//	直接运行 ./skland-attendance
//	如果没有配置，程序会自动进入交互式向导，跟着提示粘贴 / 回车即可完成配置并签到。
//
// 也支持纯环境变量 / .env 文件方式（适合 GitHub Actions / Docker）。
//
// 命令行参数：
//
//	--help, -h     显示帮助
//	--version, -v  显示版本
//	--wizard       强制进入配置向导
//	--check        仅检查配置是否完整，不执行签到
//	--env <path>   指定 .env 文件路径（默认 ./.env）
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/3049298988/skland-attendance-go/internal/config"
	"github.com/3049298988/skland-attendance-go/internal/notify"
	"github.com/3049298988/skland-attendance-go/internal/skland"
	"github.com/3049298988/skland-attendance-go/internal/store"
	"github.com/3049298988/skland-attendance-go/internal/wizard"
)

// version 编译时可通过 -ldflags "-X main.version=..." 注入真实版本号。
// 未注入时显示 dev，绝不再出现 main 这类分支名。
var version = "dev"

func main() {
	os.Exit(run())
}

func run() int {
	var (
		showVersion  = flag.Bool("version", false, "显示版本")
		showVersion2 = flag.Bool("v", false, "显示版本（简写）")
		forceWizard  = flag.Bool("wizard", false, "强制进入配置向导")
		check        = flag.Bool("check", false, "仅检查配置是否完整，不执行签到")
		verbose      = flag.Bool("verbose", false, "显示详细日志（排查问题时用）")
		envFile      = flag.String("env", "", "指定 .env 文件路径（默认 ./.env）")
	)
	flag.Usage = printHelp
	flag.Parse()

	if *showVersion || *showVersion2 {
		fmt.Printf("skland-attendance %s\n", version)
		return 0
	}

	cfg := config.Load(*envFile)

	// 需要向导的情况：显式 --wizard，或没有任何账号且处于交互式终端。
	if *forceWizard || (len(cfg.Tokens) == 0 && isInteractive()) {
		res, err := wizard.Run()
		if err != nil {
			fmt.Fprintf(os.Stderr, "❌ 向导出错: %v\n", err)
			return 1
		}
		// 用向导结果覆盖配置。
		cfg.Tokens = res.Tokens
		cfg.NotificationURLs = res.NotificationURLs
		cfg.Anonymous = res.Anonymous
	}

	fmt.Printf("🚀 森空岛每日签到（Go 版） 版本: %s\n", version)

	// 配置自检：给出明确、可操作的提示。
	if len(cfg.Tokens) == 0 {
		fmt.Println("⚠️  未配置任何账号（SKLAND_TOKENS 为空）。")
		fmt.Println("   直接运行程序（不带参数）会自动进入配置向导；")
		fmt.Println("   或复制 .env.example 为 .env 并填入森空岛凭据。")
		if *check {
			return 1
		}
		return 0
	}

	fmt.Printf("📋 账号数量: %d\n", len(cfg.Tokens))
	if len(cfg.NotificationURLs) > 0 {
		fmt.Printf("🔔 通知渠道数量: %d\n", len(cfg.NotificationURLs))
	} else {
		fmt.Println("🔕 未配置通知渠道（可选，不影响签到）")
	}
	fmt.Printf("🔁 最大重试次数: %d\n", cfg.MaxRetries)
	if cfg.Anonymous {
		fmt.Println("🕶️  已开启隐藏角色名")
	}

	if *check {
		fmt.Println("\n✅ 配置检查通过，可以正常运行签到。")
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

	result := skland.Run(skland.RunOptions{
		Tokens:     cfg.Tokens,
		MaxRetries: cfg.MaxRetries,
		Anonymous:  cfg.Anonymous,
		Store:      st,
		Logger:     collector,
		Verbose:    *verbose,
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

// isInteractive 判断当前是否处于交互式终端（用于决定是否自动进入向导）。
func isInteractive() bool {
	fi, err := os.Stdin.Stat()
	if err != nil {
		return false
	}
	return (fi.Mode() & os.ModeCharDevice) != 0
}

// printHelp 打印帮助信息。
func printHelp() {
	fmt.Println(`森空岛每日签到（Go 版）—— 傻瓜式使用说明

最简单用法：
  直接运行本程序（不带任何参数），跟着屏幕提示操作即可。
  第一次运行会自动进入配置向导，粘贴凭据、按提示操作，完成后自动签到。

用法:
  skland-attendance [选项]

选项:
  -h, --help       显示本帮助
  -v, --version    显示版本
      --wizard     强制进入配置向导（重新配置）
      --check      仅检查配置是否完整，不执行签到
      --env <路径>  指定 .env 文件路径（默认 ./.env）

进阶：也可用环境变量或 .env 文件配置（适合 GitHub Actions / Docker）:
  SKLAND_TOKENS             森空岛凭据，多个账号用逗号分隔（必填）
  SKLAND_NOTIFICATION_URLS  推送 URL，多个用逗号分隔（可选）
  SKLAND_MAX_RETRIES        单角色失败最大重试次数，默认 3（可选）
  SKLAND_ANONYMOUS          设置任意值即隐藏角色名（可选）
  SKLAND_DATA_DIR           签到状态目录，默认 .data（可选）
  DISABLE_KV                设置任意值即禁用持久化（可选）

凭据获取: 登录 https://www.skland.com/ 后打开
  https://web-api.skland.com/account/info/hg
  复制返回 JSON 中 data.content 的值（整段 JSON 直接粘贴也行）。`)
}
