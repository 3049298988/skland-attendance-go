// Package wizard 提供交互式配置向导，让用户无需了解环境变量即可完成配置。
//
// 设计目标：任何人拿到二进制文件，直接运行，按屏幕提示一步步照做（粘贴 / 输入数字 / 回车）
// 即可完成全部配置并开始签到，无需阅读文档、无需手写配置文件。
package wizard

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Result 是向导收集到的配置结果。
type Result struct {
	Tokens           []string
	NotificationURLs []string
	Anonymous        bool
}

// Run 启动交互式向导，返回用户填写的配置。
func Run() (*Result, error) {
	reader := bufio.NewReader(os.Stdin)
	res := &Result{}

	printBanner()

	// ---- 第一步：森空岛凭据（支持多账号）----
	fmt.Println("【第 1 步 / 共 3 步】填写森空岛凭据（token）")
	fmt.Println("  这是登录森空岛的「通行证」，用来代表你签到。有两种获取方式，任选一种：")
	fmt.Println()
	fmt.Println("  方式一（森空岛网页版，推荐）：")
	fmt.Println("    1. 电脑浏览器打开 https://www.skland.com/ 并登录你的账号")
	fmt.Println("    2. 再打开这个网址：https://web-api.skland.com/account/info/hg")
	fmt.Println("    3. 页面会显示一段内容（形如 {\"data\":{\"content\":\"xxxx\"}}），")
	fmt.Println("       把整段内容全部复制下来即可，程序会自动提取其中的凭据")
	fmt.Println()
	fmt.Println("  方式二（鹰角网络通行证）：")
	fmt.Println("    1. 电脑浏览器打开 https://user.hypergryph.com/login 并登录你的账号")
	fmt.Println("    2. 再打开这个网址：https://web-api.hypergryph.com/account/info/hg")
	fmt.Println("    3. 同样把页面显示的整段内容全部复制下来")
	fmt.Println()
	fmt.Println("  说明：")
	fmt.Println("    • 凭据会过期（一般约 7 天），过期后签到会提示「用户未登录」，")
	fmt.Println("      届时重新按上面步骤获取一次、重新运行本程序即可。")
	fmt.Println("    • 有多个森空岛账号？可以逐个添加，每个账号粘贴一次。")
	fmt.Println()

	for {
		tok := prompt(reader, "把复制到的凭据粘贴到这里，然后按回车：")
		tok = strings.TrimSpace(tok)
		if tok == "" {
			fmt.Println("  ⚠️  不能为空，请重新粘贴。")
			continue
		}
		res.Tokens = append(res.Tokens, tok)
		fmt.Printf("  ✅ 已添加第 %d 个账号。\n", len(res.Tokens))

		more := prompt(reader, "还要添加更多账号吗？输入 y 继续添加，直接回车表示不用了：")
		if !strings.EqualFold(strings.TrimSpace(more), "y") {
			break
		}
	}
	fmt.Println()

	// ---- 第二步：是否隐藏角色名 ----
	fmt.Println("【第 2 步 / 共 3 步】隐私设置")
	fmt.Println("  签到结果里会显示角色名（如「博士#1234」「管理员」）。")
	fmt.Println("  如果你要把结果分享/截图给别人，可以把它打码（如「博****#1234」）。")
	ans := prompt(reader, "是否隐藏角色名？输入 y 隐藏，直接回车不隐藏：")
	res.Anonymous = strings.EqualFold(strings.TrimSpace(ans), "y")
	fmt.Println()

	// ---- 第三步：推送通知（可选）----
	fmt.Println("【第 3 步 / 共 3 步】推送通知（可选）")
	fmt.Println("  配置后，每次签到结果会推送到你的手机/微信/群，方便查看。")
	fmt.Println("  不配置也完全能签到，只是结果只在屏幕显示。")
	res.NotificationURLs = setupNotify(reader)
	fmt.Println()

	// ---- 保存 ----
	envPath := envFilePath()
	if err := saveEnv(res, envPath); err != nil {
		fmt.Printf("⚠️  保存配置文件失败（不影响本次运行）：%v\n", err)
	} else {
		fmt.Printf("💾 配置已保存到 %s，下次直接运行程序即可，无需重新填写。\n", envPath)
	}
	fmt.Println("▶️  配置完成，马上开始第一次签到……")
	fmt.Println()

	return res, nil
}

// setupNotify 引导用户配置推送渠道，可添加多个。
func setupNotify(reader *bufio.Reader) []string {
	var urls []string
	for {
		fmt.Println("  支持的推送方式：")
		fmt.Println("    1) Bark（iPhone，最简单）")
		fmt.Println("    2) Server 酱（微信）")
		fmt.Println("    3) 飞书 / Lark 群机器人")
		fmt.Println("    4) Telegram")
		fmt.Println("    5) 暂时不设置推送")
		choice := prompt(reader, "请输入数字选择（直接回车表示不设置推送）：")

		var u string
		switch strings.TrimSpace(choice) {
		case "1":
			u = setupBark(reader)
		case "2":
			u = setupServerChan(reader)
		case "3":
			u = setupLark(reader)
		case "4":
			u = setupTelegram(reader)
		case "5", "":
			return urls
		default:
			fmt.Println("  ⚠️  请输入 1-5 的数字。")
			continue
		}
		if u != "" {
			urls = append(urls, u)
			fmt.Println("  ✅ 已添加推送渠道。")
		}

		more := prompt(reader, "还要再添加一个推送渠道吗？输入 y 继续，直接回车结束：")
		if !strings.EqualFold(strings.TrimSpace(more), "y") {
			return urls
		}
	}
}

func setupBark(reader *bufio.Reader) string {
	fmt.Println("  Bark（iPhone 最简单）：")
	fmt.Println("    1. App Store 搜索安装「Bark」")
	fmt.Println("    2. 打开 App，首页会显示一串以字母数字组成的 Key（也叫设备码）")
	fmt.Println("    3. 复制那串 Key 粘贴到下面（也可直接粘贴 App 里给出的完整推送地址）")
	key := strings.TrimSpace(prompt(reader, "  请粘贴你的 Bark Key："))
	if key == "" {
		return ""
	}
	// 用户可能直接粘贴完整 URL。
	if strings.HasPrefix(key, "http") {
		return strings.Replace(key, "https://", "bark://", 1)
	}
	return "bark://" + key + "@api.day.app"
}

func setupServerChan(reader *bufio.Reader) string {
	fmt.Println("  Server 酱（推送到微信）：")
	fmt.Println("    1. 打开 https://sct.ftqq.com/ 用微信扫码登录")
	fmt.Println("    2. 在「SendKey」页面复制你的 SendKey（形如 SCTxxxxxx）")
	key := strings.TrimSpace(prompt(reader, "  请粘贴你的 SendKey："))
	if key == "" {
		return ""
	}
	return "serverchan://turbo/" + key
}

func setupLark(reader *bufio.Reader) string {
	fmt.Println("  飞书 / Lark 群机器人：")
	fmt.Println("    1. 在飞书群里点「群设置 → 群机器人 → 添加机器人 → 自定义机器人」")
	fmt.Println("    2. 复制它给出的 Webhook 地址（形如 https://open.feishu.cn/open-apis/bot/v2/hook/xxxx）")
	hook := strings.TrimSpace(prompt(reader, "  请粘贴 Webhook 地址："))
	if hook == "" {
		return ""
	}
	token := hook
	if i := strings.LastIndex(hook, "/"); i >= 0 {
		token = hook[i+1:]
	}
	return "lark://" + token + "@webhook?domain=feishu"
}

func setupTelegram(reader *bufio.Reader) string {
	fmt.Println("  Telegram：")
	fmt.Println("    1. 找 @BotFather 发送 /newbot 创建机器人，拿到 botToken（形如 123456:ABC-xxx）")
	fmt.Println("    2. 找 @userinfobot 发送任意消息，拿到你的 chatId（一串数字）")
	token := strings.TrimSpace(prompt(reader, "  请输入 botToken："))
	if token == "" {
		return ""
	}
	chat := strings.TrimSpace(prompt(reader, "  请输入 chatId："))
	if chat == "" {
		return ""
	}
	return "telegram://" + token + "@bot/" + chat
}

// envFilePath 返回 .env 的保存路径：优先放在可执行文件所在目录，
// 这样在 MT 管理器等环境下无论当前工作目录是什么都能被下次运行读到。
func envFilePath() string {
	if exe, err := os.Executable(); err == nil {
		if resolved, err := filepath.EvalSymlinks(exe); err == nil {
			exe = resolved
		}
		return filepath.Join(filepath.Dir(exe), ".env")
	}
	return ".env"
}

// saveEnv 将配置写入指定路径的 .env 文件。
// 输出全部可用参数（含默认值与注释），方便用户后续手动微调，避免"参数不全"。
func saveEnv(res *Result, path string) error {
	var b strings.Builder
	b.WriteString("# ============================================================\n")
	b.WriteString("# 森空岛每日签到（Go 版）配置文件 —— 由配置向导自动生成\n")
	b.WriteString("# 如需修改，直接编辑本文件即可；删掉某行则使用默认值。\n")
	b.WriteString("# ============================================================\n\n")

	b.WriteString("# 【必填】森空岛凭据，多个账号用英文逗号分隔\n")
	b.WriteString("SKLAND_TOKENS=" + strings.Join(res.Tokens, ",") + "\n\n")

	b.WriteString("# 【可选】推送通知 URL，多个用英文逗号分隔。留空则只在控制台输出。\n")
	b.WriteString("# 支持：bark:// serverchan:// lark:// telegram:// slack:// discord:// qqbot:// json://\n")
	b.WriteString("SKLAND_NOTIFICATION_URLS=" + strings.Join(res.NotificationURLs, ",") + "\n\n")

	b.WriteString("# 【可选】单个角色签到失败时的最大重试次数，默认 3\n")
	b.WriteString("SKLAND_MAX_RETRIES=3\n\n")

	b.WriteString("# 【可选】隐藏角色名（true 开启，false 关闭），默认关闭\n")
	if res.Anonymous {
		b.WriteString("SKLAND_ANONYMOUS=true\n\n")
	} else {
		b.WriteString("SKLAND_ANONYMOUS=false\n\n")
	}

	b.WriteString("# 【可选】签到状态持久化目录，默认 .data（一般无需修改）\n")
	b.WriteString("SKLAND_DATA_DIR=.data\n\n")

	b.WriteString("# 【可选】禁用持久化（true 禁用，一般无需开启）\n")
	b.WriteString("DISABLE_KV=false\n\n")

	b.WriteString("# 【可选】自定义 DNS 服务器，逗号分隔。留空用默认公共 DNS。\n")
	b.WriteString("# 仅当你的网络环境无法解析域名时才需要设置，例如：223.5.5.5,119.29.29.29\n")
	b.WriteString("# SKLAND_DNS=223.5.5.5,119.29.29.29\n")

	return os.WriteFile(path, []byte(b.String()), 0o600)
}

// prompt 打印提示并读取一行输入。
func prompt(reader *bufio.Reader, text string) string {
	fmt.Print(text)
	line, _ := reader.ReadString('\n')
	return strings.TrimRight(line, "\r\n")
}

// printBanner 打印欢迎横幅与说明。
func printBanner() {
	fmt.Println("============================================================")
	fmt.Println("        森空岛每日签到（明日方舟 / 终末地）")
	fmt.Println("============================================================")
	fmt.Println("检测到还没有配置账号，进入「傻瓜式配置向导」。")
	fmt.Println("整个过程只需要：复制 → 粘贴 → 按回车，跟着提示做即可。")
	fmt.Println("（随时按 Ctrl+C 可以退出）")
	fmt.Println()
}
