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

// attendCharacter 带重试地签到单个角色。
func attendCharacter(c *Client, p BindingPlayer, maxRetries int, anonymous bool, onRetry func(retriesLeft int)) attendanceResult {
	label := formatCharacterName(p, anonymous)
	var res attendanceResult
	err := retry(maxRetries, time.Second, func() error {
		r, err := doAttend(c, p, label)
		if err != nil {
			return err
		}
		res = r
		return nil
	}, onRetry)
	if err != nil {
		// 「今天已签到」是正常终态，不算错误。
		if errors.Is(err, errAlreadyAttended) {
			return attendanceResult{
				success: false,
				message: fmt.Sprintf("%s 今天已经签到过了", label),
			}
		}
		return attendanceResult{
			success:  false,
			message:  fmt.Sprintf("%s 签到过程中出现未知错误: %v", label, err),
			hasError: true,
		}
	}
	return res
}

// doAttend 根据游戏类型执行一次签到。
func doAttend(c *Client, p BindingPlayer, label string) (attendanceResult, error) {
	switch p.GameID {
	case 1: // 明日方舟
		st, err := c.getArknightsStatus(p.GameID, p.UID)
		if err != nil {
			return attendanceResult{}, err
		}
		if isArknightsAttendedToday(st) {
			return attendanceResult{success: false, message: fmt.Sprintf("%s 今天已经签到过了", label)}, nil
		}
		data, err := c.attendArknights(p.GameID, p.UID)
		if err != nil {
			return attendanceResult{}, err
		}
		return attendanceResult{
			success: true,
			message: fmt.Sprintf("%s 签到成功，获得了%s", label, formatArknightsAwards(data.Awards)),
		}, nil
	case 3: // 终末地
		if p.DefaultRole == nil {
			return attendanceResult{success: false, message: fmt.Sprintf("%s 没有角色，跳过签到", label)}, nil
		}
		roleID := p.DefaultRole.RoleID
		serverID := p.DefaultRole.ServerID
		st, err := c.getEndfieldStatus(p.GameID, roleID, serverID)
		if err != nil {
			return attendanceResult{}, err
		}
		if st.HasToday {
			return attendanceResult{success: false, message: fmt.Sprintf("%s 今天已经签到过了", label)}, nil
		}
		data, err := c.attendEndfield(p.GameID, roleID, serverID)
		if err != nil {
			return attendanceResult{}, err
		}
		return attendanceResult{
			success: true,
			message: fmt.Sprintf("%s 签到成功，获得了%s", label, formatEndfieldAwards(data.AwardIDs, data.ResourceInfoMap)),
		}, nil
	default:
		return attendanceResult{
			success:  false,
			message:  fmt.Sprintf("%s 不支持的游戏 (gameId: %d)", label, p.GameID),
			hasError: true,
		}, nil
	}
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
