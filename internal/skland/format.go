package skland

import (
	"fmt"
	"strings"
	"time"
)

// 游戏 appCode 常量。
const (
	appCodeArknights = "arknights"
	appCodeEndfield  = "endfield"
)

// shanghaiLocation 使用固定 UTC+8 时区（Asia/Shanghai 无夏令时）。
var shanghaiLocation = time.FixedZone("Asia/Shanghai", 8*3600)

// todayShanghai 返回上海时区的今日日期（YYYY-MM-DD）。
func todayShanghai() string {
	return time.Now().In(shanghaiLocation).Format("2006-01-02")
}

// isArknightsAttendedToday 判断明日方舟今日是否已签到。
func isArknightsAttendedToday(st *ArknightsAttendanceStatus) bool {
	today := todayShanghai()
	for _, rec := range st.Records {
		var ts int64
		if _, err := fmt.Sscanf(rec.Ts, "%d", &ts); err != nil {
			continue
		}
		recDate := time.Unix(ts, 0).In(shanghaiLocation).Format("2006-01-02")
		if recDate == today {
			return true
		}
	}
	return false
}

// formatArknightsAwards 格式化明日方舟奖励文本。
func formatArknightsAwards(awards []ArknightsAward) string {
	parts := make([]string, 0, len(awards))
	for _, a := range awards {
		parts = append(parts, fmt.Sprintf("「%s」%d个", a.Resource.Name, a.Count))
	}
	return strings.Join(parts, ",")
}

// formatEndfieldAwards 格式化终末地奖励文本。
func formatEndfieldAwards(awardIDs []EndfieldAwardID, infoMap map[string]EndfieldResourceInfo) string {
	parts := make([]string, 0, len(awardIDs))
	for _, a := range awardIDs {
		info, ok := infoMap[a.ID]
		if !ok {
			parts = append(parts, "「未知奖励」1个")
			continue
		}
		count := info.Count
		if count == 0 {
			count = 1
		}
		parts = append(parts, fmt.Sprintf("「%s」%d个", info.Name, count))
	}
	return strings.Join(parts, ",")
}

// containsAny 判断 s 是否包含任意一个子串。
func containsAny(s string, subs ...string) bool {
	for _, sub := range subs {
		if strings.Contains(s, sub) {
			return true
		}
	}
	return false
}

// maskNickname 隐藏昵称（保留首字符，其余用 * 代替）。
func maskNickname(name string) string {
	r := []rune(name)
	if len(r) <= 1 {
		return "*"
	}
	return string(r[0]) + strings.Repeat("*", len(r)-1)
}

// formatCharacterName 生成角色展示名（含游戏前缀与隐私处理）。
func formatCharacterName(p BindingPlayer, anonymous bool) string {
	gamePrefix := ""
	if p.GameName != "" {
		gamePrefix = fmt.Sprintf("【%s】", p.GameName)
	}
	// 终末地（gameId=3）昵称在 defaultRole 里取。
	if p.GameID == 3 {
		nickname := "管理员"
		level := 0
		if p.DefaultRole != nil {
			level = p.DefaultRole.Level
			if !anonymous {
				nickname = maskNickname(p.DefaultRole.Nickname)
			}
		}
		return fmt.Sprintf("%s%s角色 %s lv.%d", gamePrefix, p.ChannelName, nickname, level)
	}
	// 明日方舟昵称格式为 "名字#数字"。
	nickName := p.NickName
	parts := strings.SplitN(nickName, "#", 2)
	if len(parts) < 2 || parts[0] == "" {
		return fmt.Sprintf("%s%s角色 %s", gamePrefix, p.ChannelName, nickName)
	}
	displayName := "博士 "
	if !anonymous {
		displayName = maskNickname(parts[0])
	}
	return fmt.Sprintf("%s%s角色 %s#%s", gamePrefix, p.ChannelName, displayName, parts[1])
}
