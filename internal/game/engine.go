package game

import (
	"fmt"
	"math/rand"
)

// Engine 游戏引擎
type Engine struct {
	State *GameState
}

// NewEngine 创建游戏引擎
func NewEngine(config map[RoleType]int) *Engine {
	players := initializePlayers(config)
	state := NewGameState(players)

	engine := &Engine{
		State: state,
	}

	engine.State.AddEvent("game_start", "游戏开始！", nil)
	return engine
}

// initializePlayers 初始化玩家和角色分配
func initializePlayers(config map[RoleType]int) []*Player {
	// 创建角色池
	roles := make([]RoleType, 0)
	for role, count := range config {
		for i := 0; i < count; i++ {
			roles = append(roles, role)
		}
	}
	playerCount := len(roles)

	// 洗牌
	rand.Shuffle(len(roles), func(i, j int) {
		roles[i], roles[j] = roles[j], roles[i]
	})

	// 分配角色
	players := make([]*Player, playerCount)
	for i := 0; i < playerCount; i++ {
		players[i] = NewPlayer(i+1, fmt.Sprintf("玩家%d", i+1), roles[i], true)
	}

	return players
}

// ProcessNightAction 处理夜间行动
func (e *Engine) ProcessNightAction(action Action) error {
	player := e.State.GetPlayer(action.PlayerID)
	if player == nil {
		return fmt.Errorf("玩家%d不存在", action.PlayerID)
	}

	if !player.IsAlive() {
		return fmt.Errorf("玩家%d已死亡", action.PlayerID)
	}

	target := e.State.GetPlayer(action.TargetID)
	if target == nil && action.TargetID > 0 {
		return fmt.Errorf("目标玩家%d不存在", action.TargetID)
	}

	switch action.Type {
	case ActionKill:
		if player.Role != RoleWerewolf {
			return fmt.Errorf("只有狼人可以杀人")
		}
		e.State.KilledPlayerID = action.TargetID
		e.State.AddAction(action)
		e.State.AddEvent("kill", fmt.Sprintf("狼人选择了目标"), action)

	case ActionCheck:
		if player.Role != RoleSeer {
			return fmt.Errorf("只有预言家可以查验")
		}
		// 使用中文描述阵营，更清晰
		campName := "好人阵营"
		if target.GetCamp() == CampEvil {
			campName = "狼人阵营"
		}
		action.Content = fmt.Sprintf("玩家%d是%s", target.ID, campName)
		e.State.AddAction(action)
		e.State.AddEvent("check", fmt.Sprintf("预言家查验了玩家%d", target.ID), action)

	case ActionProtect:
		if player.Role != RoleGuard {
			return fmt.Errorf("只有守卫可以保护")
		}
		if !player.CanProtect(action.TargetID) {
			return fmt.Errorf("不能连续两晚保护同一个人")
		}
		e.State.ProtectedPlayerID = action.TargetID
		player.LastProtectID = action.TargetID
		e.State.AddAction(action)
		e.State.AddEvent("protect", fmt.Sprintf("守卫保护了某人"), action)

	case ActionSave:
		if !player.CanUseAntidote() {
			return fmt.Errorf("女巫已使用过解药")
		}
		if action.TargetID != e.State.KilledPlayerID {
			return fmt.Errorf("只能救被狼人杀的人")
		}
		e.State.SavedByWitch = true
		player.HasUsedAntidote = true
		e.State.AddAction(action)
		e.State.AddEvent("save", "女巫使用了解药", action)

	case ActionPoison:
		if !player.CanUsePoison() {
			return fmt.Errorf("女巫已使用过毒药")
		}
		if target == nil || !target.IsAlive() {
			return fmt.Errorf("只能毒杀存活的玩家")
		}
		e.State.PoisonedPlayerID = action.TargetID
		player.HasUsedPoison = true
		e.State.AddAction(action)
		e.State.AddEvent("poison", "女巫使用了毒药", action)

	default:
		return fmt.Errorf("未知的行动类型: %s", action.Type)
	}

	return nil
}

// ResolveNight 解析夜晚结果
func (e *Engine) ResolveNight() []int {
	deadPlayers := make([]int, 0)

	// 检查狼人杀人
	if e.State.KilledPlayerID > 0 {
		// 如果被守卫保护，则不会死
		if e.State.KilledPlayerID == e.State.ProtectedPlayerID {
			e.State.AddEvent("night_result", fmt.Sprintf("第%d晚是平安夜", e.State.CurrentRound), nil)
		} else if e.State.SavedByWitch {
			// 如果被女巫救了
			e.State.AddEvent("night_result", fmt.Sprintf("第%d晚是平安夜", e.State.CurrentRound), nil)
		} else {
			// 死亡
			player := e.State.GetPlayer(e.State.KilledPlayerID)
			player.Kill()
			deadPlayers = append(deadPlayers, e.State.KilledPlayerID)
			e.State.AddEvent("death", fmt.Sprintf("第%d晚，玩家%d死了", e.State.CurrentRound, e.State.KilledPlayerID), player)
		}
	}

	// 检查女巫毒杀
	if e.State.PoisonedPlayerID > 0 {
		player := e.State.GetPlayer(e.State.PoisonedPlayerID)
		if player.IsAlive() {
			player.Kill()
			deadPlayers = append(deadPlayers, e.State.PoisonedPlayerID)
			e.State.AddEvent("death", fmt.Sprintf("第%d晚，玩家%d死了", e.State.CurrentRound, e.State.PoisonedPlayerID), player)
		}
	}

	// 如果有猎人死亡，触发猎人技能
	for _, playerID := range deadPlayers {
		player := e.State.GetPlayer(playerID)
		if player.Role == RoleHunter {
			e.State.AddEvent("hunter_skill", fmt.Sprintf("猎人%d可以开枪", playerID), player)
		}
	}

	return deadPlayers
}

// ProcessVote 处理投票
func (e *Engine) ProcessVote(voterID, targetID int) error {
	voter := e.State.GetPlayer(voterID)
	if voter == nil || !voter.IsAlive() {
		return fmt.Errorf("投票者无效")
	}

	target := e.State.GetPlayer(targetID)
	if target == nil || !target.IsAlive() {
		return fmt.Errorf("被投票者无效")
	}

	e.State.DayVotes[voterID] = targetID
	return nil
}

// VoteResult 投票结果
type VoteResult struct {
	EliminatedID int   // 被淘汰的玩家ID，-1表示无人淘汰
	TiedPlayers  []int // 平票的玩家ID列表
	IsTie        bool  // 是否平票
}

// ResolveVoting 解析投票结果，返回投票结果（可能是平票）
func (e *Engine) ResolveVoting() VoteResult {
	// 统计票数
	voteCount := make(map[int]int)
	for _, targetID := range e.State.DayVotes {
		voteCount[targetID]++
	}

	// 找出得票最多的玩家
	maxVotes := 0
	candidates := make([]int, 0)
	for playerID, votes := range voteCount {
		if votes > maxVotes {
			maxVotes = votes
			candidates = []int{playerID}
		} else if votes == maxVotes {
			candidates = append(candidates, playerID)
		}
	}

	// 检查是否平票
	if len(candidates) > 1 {
		return VoteResult{
			EliminatedID: -1,
			TiedPlayers:  candidates,
			IsTie:        true,
		}
	}

	// 唯一得票最高者
	if len(candidates) == 1 {
		return VoteResult{
			EliminatedID: candidates[0],
			TiedPlayers:  nil,
			IsTie:        false,
		}
	}

	// 无人得票
	return VoteResult{
		EliminatedID: -1,
		TiedPlayers:  nil,
		IsTie:        false,
	}
}

// EliminatePlayer 淘汰玩家
func (e *Engine) EliminatePlayer(playerID int) *Player {
	player := e.State.GetPlayer(playerID)
	if player == nil {
		return nil
	}

	player.Kill()
	// e.State.AddEvent("vote_result", fmt.Sprintf("玩家%d被投票出局，身份是%s", playerID, player.Role), player)
	e.State.AddEvent("vote_result", fmt.Sprintf("玩家%d被投票出局", playerID), player)

	return player
}

// ProcessHunterShoot 处理猎人开枪
func (e *Engine) ProcessHunterShoot(hunterID, targetID int) error {
	hunter := e.State.GetPlayer(hunterID)
	if hunter == nil || hunter.Role != RoleHunter {
		return fmt.Errorf("只有猎人可以开枪")
	}

	target := e.State.GetPlayer(targetID)
	if target == nil || !target.IsAlive() {
		return fmt.Errorf("目标无效")
	}

	target.Kill()
	e.State.AddEvent("hunter_shoot", fmt.Sprintf("猎人%d开枪带走了玩家%d", hunterID, targetID), target)

	return nil
}

// CheckGameOver 检查游戏是否结束
func (e *Engine) CheckGameOver() bool {
	isOver, winner := e.State.CheckWinCondition()
	if isOver {
		e.State.IsGameOver = true
		e.State.Winner = winner
		e.State.CurrentPhase = PhaseEnd
		e.State.AddEvent("game_over", fmt.Sprintf("游戏结束！%s阵营获胜", winner), winner)
	}
	return isOver
}

// GetNightActionPlayers 获取需要在夜间行动的玩家
func (e *Engine) GetNightActionPlayers() []*Player {
	players := make([]*Player, 0)

	// 狼人
	werewolves := e.State.GetAlivePlayersByRole(RoleWerewolf)
	players = append(players, werewolves...)

	// 预言家
	seers := e.State.GetAlivePlayersByRole(RoleSeer)
	players = append(players, seers...)

	// 守卫
	guards := e.State.GetAlivePlayersByRole(RoleGuard)
	players = append(players, guards...)

	// 女巫
	witches := e.State.GetAlivePlayersByRole(RoleWitch)
	players = append(players, witches...)

	return players
}

// GetGameRoles 获取游戏中所有角色类型（去重）
func (e *Engine) GetGameRoles() []RoleType {
	roleMap := make(map[RoleType]bool)
	for _, player := range e.State.Players {
		roleMap[player.Role] = true
	}

	roles := make([]RoleType, 0, len(roleMap))
	// 按照固定顺序返回角色
	roleOrder := []RoleType{RoleWerewolf, RoleSeer, RoleGuard, RoleWitch, RoleHunter, RoleVillager}
	for _, role := range roleOrder {
		if roleMap[role] {
			roles = append(roles, role)
		}
	}

	return roles
}
