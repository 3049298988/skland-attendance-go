package skland

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

// Store 抽象签到状态持久化，用于记录某账号某天是否已签到成功。
type Store interface {
	// Has 判断 key 是否存在。
	Has(key string) (bool, error)
	// Set 写入 key。
	Set(key string) error
}

// generateAttendanceKey 生成签到状态 key：token 的 SHA256 + 上海时区日期。
func generateAttendanceKey(token string) string {
	sum := sha256.Sum256([]byte(token))
	return fmt.Sprintf("attendance:%s:%s", hex.EncodeToString(sum[:]), todayShanghai())
}

// RunOptions 汇总一次签到运行所需的参数。
type RunOptions struct {
	Tokens     []string
	MaxRetries int
	Anonymous  bool
	Store      Store // 可为 nil，表示不持久化
	Logger     Logger
	Verbose    bool // 是否输出详细步骤日志
}

// accountOutcome 单个账号的处理结果，由 Run 统一记账，避免 processAccount 直接改动全局统计。
type accountOutcome struct {
	skipped   bool               // 今天已签到，整账号跳过
	failed    bool               // 处理过程中出现错误或存在失败角色
	gameStats map[int]*GameStats // 本账号各游戏的统计（待合并到总结果）
}

// Run 执行完整的签到流程，返回汇总结果。
func Run(opts RunOptions) RunResult {
	logger := opts.Logger
	result := RunResult{
		CharactersByGame: make(map[int]*GameStats),
	}
	result.Accounts.Total = len(opts.Tokens)

	if len(opts.Tokens) == 0 {
		logger.Log("未配置任何账号，跳过签到任务")
		return result
	}

	logger.Notify("## 森空岛每日签到")

	for i, token := range opts.Tokens {
		accountNumber := i + 1
		outcome := processAccount(token, accountNumber, len(opts.Tokens), opts)

		// 合并本账号的游戏统计到总结果。
		for gameID, gs := range outcome.gameStats {
			total, ok := result.CharactersByGame[gameID]
			if !ok {
				result.CharactersByGame[gameID] = gs
				continue
			}
			total.Total += gs.Total
			total.Succeeded += gs.Succeeded
			total.AlreadyAttended += gs.AlreadyAttended
			total.Failed += gs.Failed
		}

		// 记账。
		switch {
		case outcome.skipped:
			result.Accounts.Skipped++
		case outcome.failed:
			result.HasFailed = true
			result.Accounts.Failed++
			result.Accounts.FailedIndexes = append(result.Accounts.FailedIndexes, accountNumber)
		default:
			result.Accounts.Successful++
		}
	}

	printSummary(logger, &result)
	return result
}

// processAccount 处理单个账号的签到，返回该账号的处理结果（不直接修改全局统计）。
func processAccount(token string, accountNumber, totalAccounts int, opts RunOptions) accountOutcome {
	logger := opts.Logger
	outcome := accountOutcome{gameStats: make(map[int]*GameStats)}

	// 检查今天是否已签到。
	attendanceKey := generateAttendanceKey(token)
	if opts.Store != nil {
		has, err := opts.Store.Has(attendanceKey)
		if err != nil {
			logger.Notify(fmt.Sprintf("\n--- 账号 %d/%d ---", accountNumber, totalAccounts))
			logger.InfoError(fmt.Sprintf("处理失败: 读取签到状态失败: %v", err))
			outcome.failed = true
			return outcome
		}
		if has {
			logger.Notify(fmt.Sprintf("\n--- 账号 %d/%d ---", accountNumber, totalAccounts))
			logger.Info("今天已经签到过，跳过")
			outcome.skipped = true
			return outcome
		}
	}

	logger.Notify(fmt.Sprintf("\n--- 账号 %d/%d ---", accountNumber, totalAccounts))
	logger.Info("开始处理...")

	debug := func(format string, args ...interface{}) {
		if opts.Verbose {
			logger.Log(fmt.Sprintf("  [调试] "+format, args...))
		}
	}

	client, characters, err := loginAndBind(token, debug)
	if err != nil {
		logger.InfoError(fmt.Sprintf("处理失败: %v", err))
		outcome.failed = true
		return outcome
	}

	accountHasError := false
	for _, p := range characters {
		gs, ok := outcome.gameStats[p.GameID]
		if !ok {
			gs = &GameStats{GameName: p.GameName}
			outcome.gameStats[p.GameID] = gs
		}
		gs.Total++

		res := attendCharacter(client, p, opts.MaxRetries, opts.Anonymous, func(retriesLeft int) {
			logger.Log(fmt.Sprintf("操作失败，剩余重试次数: %d", retriesLeft))
		})

		if res.hasError {
			logger.InfoError(res.message)
			gs.Failed++
			accountHasError = true
		} else {
			logger.Info(res.message)
			if res.success {
				gs.Succeeded++
			} else {
				gs.AlreadyAttended++
			}
		}
	}

	if accountHasError {
		outcome.failed = true
		return outcome
	}

	// 全部角色成功才记录签到状态。
	if opts.Store != nil {
		if err := opts.Store.Set(attendanceKey); err != nil {
			logger.Log(fmt.Sprintf("写入签到状态失败: %v", err))
		}
	}
	return outcome
}

// loginAndBind 完成一次登录并获取待签到的角色列表（设备指纹 → OAuth → 凭据 → 绑定 → 展开）。
func loginAndBind(token string, debug func(string, ...interface{})) (*Client, []BindingPlayer, error) {
	debug("获取设备指纹...")
	client, err := NewClient()
	if err != nil {
		return nil, nil, err
	}
	debug("设备指纹获取成功")

	debug("用 token 换取 OAuth 授权码...")
	code, err := client.grantAuthorizeCode(token)
	if err != nil {
		return nil, nil, err
	}
	debug("OAuth 授权码获取成功")

	debug("用授权码换取凭据 (cred/token)...")
	if err := client.signIn(code); err != nil {
		return nil, nil, err
	}
	debug("凭据获取成功")

	debug("查询账号绑定的游戏角色...")
	groups, err := client.getBinding()
	if err != nil {
		return nil, nil, err
	}
	debug("绑定信息获取成功，共 %d 组绑定", len(groups))

	return client, expandCharacters(groups), nil
}

// printSummary 输出执行摘要到通知。
func printSummary(logger Logger, result *RunResult) {
	logger.Notify("\n========== 执行摘要 ==========")
	logger.Notify("账号统计:")
	logger.Notify(fmt.Sprintf("  • 总数: %d", result.Accounts.Total))
	logger.Notify(fmt.Sprintf("  • 成功: %d", result.Accounts.Successful))
	logger.Notify(fmt.Sprintf("  • 跳过: %d", result.Accounts.Skipped))
	if result.Accounts.Failed > 0 {
		idx := ""
		for i, n := range result.Accounts.FailedIndexes {
			if i > 0 {
				idx += ", "
			}
			idx += fmt.Sprintf("#%d", n)
		}
		logger.NotifyError(fmt.Sprintf("  • 失败: %d (账号 %s)", result.Accounts.Failed, idx))
	}

	if len(result.CharactersByGame) > 0 {
		for _, gs := range result.CharactersByGame {
			logger.Notify(fmt.Sprintf("\n【%s】角色统计:", gs.GameName))
			logger.Notify(fmt.Sprintf("  • 总数: %d", gs.Total))
			logger.Notify(fmt.Sprintf("  • 本次签到成功: %d", gs.Succeeded))
			logger.Notify(fmt.Sprintf("  • 今天已签到: %d", gs.AlreadyAttended))
			if gs.Failed > 0 {
				logger.NotifyError(fmt.Sprintf("  • 签到失败: %d", gs.Failed))
			}
		}
	}
}
