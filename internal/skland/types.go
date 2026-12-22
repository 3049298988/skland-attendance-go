package skland

// 森空岛接口返回的数据结构定义，字段命名与上游 skland-kit 保持一致。

// BindingPlayer 表示一个绑定的游戏角色（明日方舟的一个账号 / 终末地的一个角色）。
type BindingPlayer struct {
	GameID      int            `json:"gameId"`
	GameName    string         `json:"gameName"`
	NickName    string         `json:"nickName"`
	ChannelName string         `json:"channelName"`
	UID         string         `json:"uid"`
	Roles       []EndfieldRole `json:"roles"`
	DefaultRole *EndfieldRole  `json:"-"`
}

// EndfieldRole 终末地角色信息（终末地按角色独立签到）。
type EndfieldRole struct {
	RoleID   string `json:"roleId"`
	ServerID string `json:"serverId"`
	Nickname string `json:"nickname"`
	Level    int    `json:"level"`
}

// BindingGroup 绑定接口返回的一组游戏绑定（按 appCode 区分）。
type BindingGroup struct {
	AppCode     string          `json:"appCode"`
	BindingList []BindingPlayer `json:"bindingList"`
}

// ArknightsAttendanceStatus 明日方舟签到状态。
type ArknightsAttendanceStatus struct {
	Records []struct {
		Ts string `json:"ts"`
	} `json:"records"`
}

// EndfieldAttendanceStatus 终末地签到状态。
type EndfieldAttendanceStatus struct {
	HasToday bool `json:"hasToday"`
}

// ArknightsAward 明日方舟签到奖励。
type ArknightsAward struct {
	Resource struct {
		Name string `json:"name"`
	} `json:"resource"`
	Count int `json:"count"`
}

// ArknightsAttendanceData 明日方舟签到结果数据。
type ArknightsAttendanceData struct {
	Awards []ArknightsAward `json:"awards"`
}

// EndfieldAwardID 终末地奖励 ID。
type EndfieldAwardID struct {
	ID string `json:"id"`
}

// EndfieldResourceInfo 终末地奖励资源详情。
type EndfieldResourceInfo struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

// EndfieldAttendanceData 终末地签到结果数据。
type EndfieldAttendanceData struct {
	AwardIDs        []EndfieldAwardID               `json:"awardIds"`
	ResourceInfoMap map[string]EndfieldResourceInfo `json:"resourceInfoMap"`
}
