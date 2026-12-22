package skland

import "fmt"

// attendanceHandler 描述一个游戏的签到处理器。
//
// 采用与上游 TypeScript 版一致的「注册表 + 处理器」设计：新增一个游戏时，
// 只需实现一个 attendanceHandler 并在 init 中 register，核心流程无需改动。
type attendanceHandler struct {
	// GameID 森空岛游戏 ID（明日方舟=1，终末地=3）。
	GameID int
	// GameName 游戏显示名，用于统计摘要。
	GameName string
	// Validate 签到前的角色校验，返回非空字符串表示跳过原因（跳过且不算错误）。
	// 为 nil 时表示无需校验。
	Validate func(BindingPlayer) string
	// Attend 执行一次签到。返回 errAlreadyAttended 表示今天已签到。
	Attend func(c *Client, p BindingPlayer) (attendanceResult, error)
}

// attendanceHandlers 游戏 ID 到签到处理器的注册表。
var attendanceHandlers = map[int]attendanceHandler{}

// registerHandler 注册签到处理器（重复注册会覆盖）。
func registerHandler(h attendanceHandler) {
	attendanceHandlers[h.GameID] = h
}

// init 注册内置游戏处理器。新增游戏只需在此追加一行 registerHandler。
func init() {
	registerHandler(arknightsHandler)
	registerHandler(endfieldHandler)
}

// arknightsHandler 明日方舟签到处理器。
var arknightsHandler = attendanceHandler{
	GameID:   1,
	GameName: "明日方舟",
	Attend: func(c *Client, p BindingPlayer) (attendanceResult, error) {
		st, err := c.getArknightsStatus(p.GameID, p.UID)
		if err != nil {
			return attendanceResult{}, err
		}
		if isArknightsAttendedToday(st) {
			return attendanceResult{}, errAlreadyAttended
		}
		data, err := c.attendArknights(p.GameID, p.UID)
		if err != nil {
			return attendanceResult{}, err
		}
		return attendanceResult{
			success: true,
			message: fmt.Sprintf("签到成功，获得了%s", formatArknightsAwards(data.Awards)),
		}, nil
	},
}

// endfieldHandler 终末地签到处理器（每个角色独立签到）。
var endfieldHandler = attendanceHandler{
	GameID:   3,
	GameName: "明日方舟：终末地",
	Validate: func(p BindingPlayer) string {
		if p.DefaultRole == nil {
			return "没有角色"
		}
		return ""
	},
	Attend: func(c *Client, p BindingPlayer) (attendanceResult, error) {
		roleID := p.DefaultRole.RoleID
		serverID := p.DefaultRole.ServerID
		st, err := c.getEndfieldStatus(p.GameID, roleID, serverID)
		if err != nil {
			return attendanceResult{}, err
		}
		if st.HasToday {
			return attendanceResult{}, errAlreadyAttended
		}
		data, err := c.attendEndfield(p.GameID, roleID, serverID)
		if err != nil {
			return attendanceResult{}, err
		}
		return attendanceResult{
			success: true,
			message: fmt.Sprintf("签到成功，获得了%s", formatEndfieldAwards(data.AwardIDs, data.ResourceInfoMap)),
		}, nil
	},
}
