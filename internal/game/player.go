package game

import "fmt"

// PlayerStatus 玩家状态
type PlayerStatus string

const (
	StatusAlive PlayerStatus = "alive" // 存活
	StatusDead  PlayerStatus = "dead"  // 死亡
)

// Player 玩家
type Player struct {
	ID     int          // 玩家ID
	Name   string       // 玩家名称
	Role   RoleType     // 角色
	Status PlayerStatus // 状态
	IsAI   bool         // 是否是AI

	// 特殊能力使用记录
	HasUsedPoison   bool // 女巫是否使用过毒药
	HasUsedAntidote bool // 女巫是否使用过解药
	LastProtectID   int  // 守卫上次保护的玩家ID（不能连续保护同一人）
}

// NewPlayer 创建新玩家
func NewPlayer(id int, name string, role RoleType, isAI bool) *Player {
	return &Player{
		ID:            id,
		Name:          name,
		Role:          role,
		Status:        StatusAlive,
		IsAI:          isAI,
		LastProtectID: -1,
	}
}

// IsAlive 是否存活
func (p *Player) IsAlive() bool {
	return p.Status == StatusAlive
}

// Kill 杀死玩家
func (p *Player) Kill() {
	p.Status = StatusDead
}

// GetCamp 获取玩家阵营
func (p *Player) GetCamp() Camp {
	return p.Role.GetCamp()
}

// CanProtect 守卫是否可以保护指定玩家
func (p *Player) CanProtect(targetID int) bool {
	if p.Role != RoleGuard {
		return false
	}
	// 不能连续两晚保护同一个人
	return p.LastProtectID != targetID
}

// CanUsePoison 女巫是否可以使用毒药
func (p *Player) CanUsePoison() bool {
	return p.Role == RoleWitch && !p.HasUsedPoison
}

// CanUseAntidote 女巫是否可以使用解药
func (p *Player) CanUseAntidote() bool {
	return p.Role == RoleWitch && !p.HasUsedAntidote
}

func (p *Player) String() string {
	status := "存活"
	if !p.IsAlive() {
		status = "死亡"
	}
	return fmt.Sprintf("玩家%d(%s) - %s [%s]", p.ID, p.Name, p.Role, status)
}
