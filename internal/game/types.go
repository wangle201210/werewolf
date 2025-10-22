package game

import "fmt"

// RoleType 角色类型
type RoleType string

const (
	RoleWerewolf RoleType = "werewolf" // 狼人
	RoleVillager RoleType = "villager" // 村民
	RoleSeer     RoleType = "seer"     // 预言家
	RoleGuard    RoleType = "guard"    // 守卫
	RoleWitch    RoleType = "witch"    // 女巫
	RoleHunter   RoleType = "hunter"   // 猎人
)

// Camp 阵营
type Camp string

const (
	CampGood Camp = "good" // 好人阵营
	CampEvil Camp = "evil" // 狼人阵营
)

// GetCamp 获取角色的阵营
func (r RoleType) GetCamp() Camp {
	if r == RoleWerewolf {
		return CampEvil
	}
	return CampGood
}

// String 角色中文名称
func (r RoleType) String() string {
	switch r {
	case RoleWerewolf:
		return "狼人"
	case RoleVillager:
		return "村民"
	case RoleSeer:
		return "预言家"
	case RoleGuard:
		return "守卫"
	case RoleWitch:
		return "女巫"
	case RoleHunter:
		return "猎人"
	default:
		return string(r)
	}
}

// Phase 游戏阶段
type Phase string

const (
	PhaseNight  Phase = "night"  // 夜晚
	PhaseDay    Phase = "day"    // 白天
	PhaseVoting Phase = "voting" // 投票阶段
	PhaseEnd    Phase = "end"    // 游戏结束
)

// String 阶段中文名称
func (p Phase) String() string {
	switch p {
	case PhaseNight:
		return "夜晚"
	case PhaseDay:
		return "白天"
	case PhaseVoting:
		return "投票"
	case PhaseEnd:
		return "游戏结束"
	default:
		return string(p)
	}
}

// ActionType 行动类型
type ActionType string

const (
	ActionKill    ActionType = "kill"    // 狼人杀人
	ActionCheck   ActionType = "check"   // 预言家查验
	ActionProtect ActionType = "protect" // 守卫保护
	ActionPoison  ActionType = "poison"  // 女巫毒杀
	ActionSave    ActionType = "save"    // 女巫救人
	ActionShoot   ActionType = "shoot"   // 猎人射杀
	ActionVote    ActionType = "vote"    // 投票
	ActionSpeak   ActionType = "speak"   // 发言
)

// Action 玩家行动
type Action struct {
	PlayerID   int        // 行动者ID
	Type       ActionType // 行动类型
	TargetID   int        // 目标玩家ID（如果有）
	Content    string     // 行动内容（如发言内容）
	Successful bool       // 行动是否成功
}

func (a Action) String() string {
	switch a.Type {
	case ActionKill:
		return fmt.Sprintf("狼人选择杀死玩家%d", a.TargetID)
	case ActionCheck:
		return fmt.Sprintf("玩家%d查验玩家%d: %s", a.PlayerID, a.TargetID, a.Content)
	case ActionProtect:
		return fmt.Sprintf("玩家%d选择保护玩家%d", a.PlayerID, a.TargetID)
	case ActionPoison:
		return fmt.Sprintf("玩家%d选择毒杀玩家%d", a.PlayerID, a.TargetID)
	case ActionSave:
		return fmt.Sprintf("玩家%d选择救玩家%d", a.PlayerID, a.TargetID)
	case ActionShoot:
		return fmt.Sprintf("玩家%d选择射杀玩家%d", a.PlayerID, a.TargetID)
	case ActionVote:
		return fmt.Sprintf("玩家%d投票给玩家%d", a.PlayerID, a.TargetID)
	case ActionSpeak:
		return fmt.Sprintf("玩家%d发言: %s", a.PlayerID, a.Content)
	default:
		return fmt.Sprintf("玩家%d执行了%s", a.PlayerID, a.Type)
	}
}

// GameEvent 游戏事件
type GameEvent struct {
	Round   int    // 回合数
	Phase   Phase  // 阶段
	Type    string // 事件类型
	Message string // 事件消息
	Details any    // 事件详情
}

func (e GameEvent) String() string {
	return fmt.Sprintf("[第%d回合 %s] %s", e.Round, e.Phase, e.Message)
}
