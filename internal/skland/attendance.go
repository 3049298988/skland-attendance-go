package skland

import (
	"errors"
	"fmt"
	"time"
)

// Logger 抽象签到过程中的消息收集与输出，便于主程序接入控制台与推送。
type Logger interface {
	// Info 输出到控制台并收集到通知。
	Info(msg string)
	// InfoError 输出错误到控制台并收集到通知。
	InfoError(msg string)
	// Log 仅输出到控制台。
	Log(msg string)
	// Notify 仅收集到通知。
	Notify(msg string)
	// NotifyError 收集错误信息到通知。
	NotifyError(msg string)
}

// GameStats 单个游戏的签到统计。
type GameStats struct {
	GameName        string
	Total           int
	Succeeded       int // 本次签到成功
	AlreadyAttended int // 今天已签到
	Failed          int // 签到失败
}

// AccountStats 账号维度的统计。
type AccountStats struct {
	Total         int
	Successful    int // 所有角色都成功的账号
	Skipped       int // 今天已签到的账号
	Failed        int // 有失败的账号
	FailedIndexes []int
}

// RunResult 一次签到运行的汇总结果。
type RunResult struct {
	Accounts         AccountStats
	CharactersByGame map[int]*GameStats
	HasFailed        bool
}

// retry 带重试地执行 fn，失败时按剩余次数重试。
// 若 fn 返回 errAlreadyAttended（今天已签到）这类业务终态错误，则立即返回，绝不重试。
func retry(retries int, delay time.Duration, fn func() error, onRetry func(retriesLeft int)) error {
	err := fn()
	if err == nil {
		return nil
	}
	// 业务终态错误（如已签到）重试也不会成功，直接返回。
	if errors.Is(err, errAlreadyAttended) {
		return err
	}
	if retries > 0 {
		if onRetry != nil {
			onRetry(retries)
		}
		time.Sleep(delay)
		return retry(retries-1, delay, fn, onRetry)
	}
	return err
}

// attendanceResult 单个角色签到的结果。
type attendanceResult struct {
	success  bool
	message  string
	hasError bool
}

// attendCharacter 带重试地签到单个角色，并统一拼接角色名到结果消息。
func attendCharacter(c *Client, p BindingPlayer, maxRetries int, anonymous bool, onRetry func(retriesLeft int)) attendanceResult {
	label := formatCharacterName(p, anonymous)
	var res attendanceResult
	err := retry(maxRetries, time.Second, func() error {
		r, err := doAttend(c, p)
		if err != nil {
			return err
		}
		res = r
		return nil
	}, onRetry)
	if err != nil {
		// 「今天已签到」是正常终态，不算错误。
		if errors.Is(err, errAlreadyAttended) {
			return attendanceResult{message: fmt.Sprintf("%s 今天已经签到过了", label)}
		}
		return attendanceResult{
			hasError: true,
			message:  fmt.Sprintf("%s 签到过程中出现未知错误: %v", label, err),
		}
	}
	res.message = fmt.Sprintf("%s %s", label, res.message)
	return res
}

// doAttend 通过注册表调度对应游戏的签到处理器。
// 返回的 message 不含角色名（由 attendCharacter 统一拼接），便于处理器复用。
func doAttend(c *Client, p BindingPlayer) (attendanceResult, error) {
	h, ok := attendanceHandlers[p.GameID]
	if !ok {
		return attendanceResult{
			hasError: true,
			message:  fmt.Sprintf("不支持的游戏 (gameId: %d)", p.GameID),
		}, nil
	}
	// 前置校验：返回跳过原因时视为正常跳过（不算错误）。
	if h.Validate != nil {
		if reason := h.Validate(p); reason != "" {
			return attendanceResult{message: reason + "，跳过签到"}, nil
		}
	}
	return h.Attend(c, p)
}

// expandCharacters 将绑定信息展开为待签到的角色列表。
// 终末地按单个角色展开（每个 role 独立签到），明日方舟按绑定账号展开。
func expandCharacters(groups []BindingGroup) []BindingPlayer {
	var out []BindingPlayer
	for _, g := range groups {
		if g.AppCode != appCodeArknights && g.AppCode != appCodeEndfield {
			continue
		}
		for _, player := range g.BindingList {
			if g.AppCode == appCodeEndfield {
				if len(player.Roles) > 0 {
					for _, role := range player.Roles {
						r := role
						cp := player
						cp.DefaultRole = &r
						cp.Roles = []EndfieldRole{r}
						out = append(out, cp)
					}
				} else {
					out = append(out, player)
				}
			} else {
				out = append(out, player)
			}
		}
	}
	return out
}
