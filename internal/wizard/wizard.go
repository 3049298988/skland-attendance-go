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
	fmt.Println("  获取方法：")
	fmt.Println("    1. 电脑浏览器打开 https://www.skland.com/ 并登录")
	fmt.Println("    2. 再打开这个网址：https://web-api.skland.com/account/info/hg")
	fmt.Println("    3. 页面会显示一段内容，把整段内容全部复制下来")
	fmt.Println("       （直接复制整段 JSON 也行，程序会自动识别）")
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
	ans := prompt(reader, "是否隐藏角色名（签到结果里把名字打码）？输入 y 隐藏，直接回车不隐藏：")
	res.Anonymous = strings.EqualFold(strings.TrimSpace(ans), "y")
	fmt.Println()

	// ---- 第三步：推送通知（可选）----
	fmt.Println("【第 3 步 / 共 3 步】推送通知（可选，不设置也能签到，只是结果只在屏幕显示）")
	res.NotificationURLs = setupNotify(reader)
	fmt.Println()

	// ---- 保存 ----
	envPath := envFilePath()
	if err := saveEnv(res, envPath); err != nil {
		fmt.Printf("⚠️  保存配置文件失败（不影响本次运行）：%v\n", err)
	} else {
		fmt.Printf("💾 配置已保存到 %s，下次直接运行程序即可，无需重新填写。\n", envPath)
	}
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
	fmt.Println("  Bark 配置：打开手机 Bark App，首页能看到一串以字母数字组成的 Key（也叫设备码）。")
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
	fmt.Println("  Server 酱配置：打开 https://sct.ftqq.com/ 登录后复制 SendKey（形如 SCTxxxxxx）。")
	key := strings.TrimSpace(prompt(reader, "  请粘贴你的 SendKey："))
	if key == "" {
		return ""
	}
	return "serverchan://turbo/" + key
}

func setupLark(reader *bufio.Reader) string {
	fmt.Println("  飞书配置：在飞书群里添加「自定义机器人」，复制 Webhook 地址（形如 https://open.feishu.cn/open-apis/bot/v2/hook/xxxx）。")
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
	fmt.Println("  Telegram 配置：找 @BotFather 创建机器人拿到 botToken；再找 @userinfobot 拿到你的 chatId。")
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
func saveEnv(res *Result, path string) error {
	var b strings.Builder
	b.WriteString("# 由配置向导自动生成\n")
	b.WriteString("SKLAND_TOKENS=" + strings.Join(res.Tokens, ",") + "\n")
	if len(res.NotificationURLs) > 0 {
		b.WriteString("SKLAND_NOTIFICATION_URLS=" + strings.Join(res.NotificationURLs, ",") + "\n")
	}
	if res.Anonymous {
		b.WriteString("SKLAND_ANONYMOUS=true\n")
	}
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
