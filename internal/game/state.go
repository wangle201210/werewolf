package game

import (
	"fmt"
	"strings"
)

// GameState 游戏状态
type GameState struct {
	Players      []*Player   // 所有玩家
	CurrentPhase Phase       // 当前阶段
	CurrentRound int         // 当前回合数
	History      []GameEvent // 历史事件
	NightActions []Action    // 夜间行动记录
	DayVotes     map[int]int // 白天投票记录 playerID -> targetID
	IsGameOver   bool        // 游戏是否结束
	Winner       Camp        // 获胜阵营

	// 当晚行动结果
	KilledPlayerID    int  // 被狼人杀的玩家ID
	ProtectedPlayerID int  // 被守卫保护的玩家ID
	PoisonedPlayerID  int  // 被女巫毒死的玩家ID
	SavedByWitch      bool // 是否被女巫救了
}

// NewGameState 创建新游戏状态
func NewGameState(players []*Player) *GameState {
	return &GameState{
		Players:           players,
		CurrentPhase:      PhaseNight,
		CurrentRound:      1,
		History:           make([]GameEvent, 0),
		NightActions:      make([]Action, 0),
		DayVotes:          make(map[int]int),
		KilledPlayerID:    -1,
		ProtectedPlayerID: -1,
		PoisonedPlayerID:  -1,
	}
}

// GetPlayer 获取玩家
func (s *GameState) GetPlayer(id int) *Player {
	for _, p := range s.Players {
		if p.ID == id {
			return p
		}
	}
	return nil
}

// GetAlivePlayers 获取存活玩家
func (s *GameState) GetAlivePlayers() []*Player {
	alive := make([]*Player, 0)
	for _, p := range s.Players {
		if p.IsAlive() {
			alive = append(alive, p)
		}
	}
	return alive
}

// GetAlivePlayersByCamp 获取指定阵营的存活玩家
func (s *GameState) GetAlivePlayersByCamp(camp Camp) []*Player {
	players := make([]*Player, 0)
	for _, p := range s.Players {
		if p.IsAlive() && p.GetCamp() == camp {
			players = append(players, p)
		}
	}
	return players
}

// GetAlivePlayersByRole 获取指定角色的存活玩家
func (s *GameState) GetAlivePlayersByRole(role RoleType) []*Player {
	players := make([]*Player, 0)
	for _, p := range s.Players {
		if p.IsAlive() && p.Role == role {
			players = append(players, p)
		}
	}
	return players
}

// AddEvent 添加事件
func (s *GameState) AddEvent(eventType, message string, details any) {
	event := GameEvent{
		Round:   s.CurrentRound,
		Phase:   s.CurrentPhase,
		Type:    eventType,
		Message: message,
		Details: details,
	}
	s.History = append(s.History, event)
}

// AddAction 添加行动
func (s *GameState) AddAction(action Action) {
	s.NightActions = append(s.NightActions, action)
}

// CheckWinCondition 检查胜利条件
func (s *GameState) CheckWinCondition() (bool, Camp) {
	aliveGood := s.GetAlivePlayersByCamp(CampGood)
	aliveEvil := s.GetAlivePlayersByCamp(CampEvil)

	// 狼人全部出局，好人获胜
	if len(aliveEvil) == 0 {
		return true, CampGood
	}

	// 好人数量 <= 狼人数量，狼人获胜
	if len(aliveGood) <= len(aliveEvil) {
		return true, CampEvil
	}

	return false, ""
}

// NextPhase 进入下一阶段
func (s *GameState) NextPhase() {
	switch s.CurrentPhase {
	case PhaseNight:
		s.CurrentPhase = PhaseDay
		s.ResetNightActions()
	case PhaseDay:
		s.CurrentPhase = PhaseVoting
	case PhaseVoting:
		s.CurrentPhase = PhaseNight
		s.CurrentRound++
		s.DayVotes = make(map[int]int)
	}
}

// ResetNightActions 重置夜间行动
func (s *GameState) ResetNightActions() {
	s.NightActions = make([]Action, 0)
	s.KilledPlayerID = -1
	s.ProtectedPlayerID = -1
	s.PoisonedPlayerID = -1
	s.SavedByWitch = false
}

// GetStaticInfo 获取静态游戏信息（用于SystemMessage）
func (s *GameState) GetStaticInfo(playerID int) string {
	var sb strings.Builder

	currentPlayer := s.GetPlayer(playerID)
	if currentPlayer == nil {
		return ""
	}

	sb.WriteString(fmt.Sprintf("=== 游戏状态 ===\n"))
	sb.WriteString(fmt.Sprintf("回合: %d, 阶段: %s\n", s.CurrentRound, s.CurrentPhase))

	// 如果是狼人，显示队友信息
	if currentPlayer.Role == RoleWerewolf {
		sb.WriteString(fmt.Sprintf("\n你的身份: 狼人\n"))
		sb.WriteString(fmt.Sprintf("狼人队友:\n"))
		werewolves := s.GetAlivePlayersByRole(RoleWerewolf)
		for _, w := range werewolves {
			if w.ID != playerID {
				sb.WriteString(fmt.Sprintf("- 玩家%d (%s) [狼人]\n", w.ID, w.Name))
			} else {
				sb.WriteString(fmt.Sprintf("- 玩家%d (%s) [你自己]\n", w.ID, w.Name))
			}
		}
		// 也显示已死亡的狼人队友
		for _, p := range s.Players {
			if !p.IsAlive() && p.Role == RoleWerewolf {
				sb.WriteString(fmt.Sprintf("- 玩家%d (%s) [已死亡]\n", p.ID, p.Name))
			}
		}
	} else {
		sb.WriteString(fmt.Sprintf("\n你的身份: %s\n", currentPlayer.Role))
	}

	sb.WriteString(fmt.Sprintf("\n存活玩家:\n"))
	for _, p := range s.GetAlivePlayers() {
		if p.ID == playerID {
			sb.WriteString(fmt.Sprintf("- 玩家%d (%s) [你自己]\n", p.ID, p.Name))
		} else if currentPlayer.Role == RoleWerewolf && p.Role == RoleWerewolf {
			sb.WriteString(fmt.Sprintf("- 玩家%d (%s) [狼人队友]\n", p.ID, p.Name))
		} else {
			sb.WriteString(fmt.Sprintf("- 玩家%d (%s)\n", p.ID, p.Name))
		}
	}

	sb.WriteString(fmt.Sprintf("\n已出局玩家:\n"))
	for _, p := range s.Players {
		if !p.IsAlive() {
			sb.WriteString(fmt.Sprintf("- 玩家%d (%s)\n", p.ID, p.Name))
		}
	}

	// 如果是预言家，显示历史查验记录
	if currentPlayer.Role == RoleSeer {
		sb.WriteString(fmt.Sprintf("\n你的查验记录:\n"))
		hasChecks := false
		// 从历史事件中找出预言家的查验记录
		for _, event := range s.History {
			if event.Type == "check" {
				if action, ok := event.Details.(Action); ok {
					if action.PlayerID == playerID {
						target := s.GetPlayer(action.TargetID)
						if target != nil {
							sb.WriteString(fmt.Sprintf("- 第%d回合: 查验玩家%d(%s) -> %s\n",
								event.Round, target.ID, target.Name, action.Content))
							hasChecks = true
						}
					}
				}
			}
		}
		if !hasChecks {
			sb.WriteString("- 暂无查验记录\n")
		}
	}

	return sb.String()
}

// GetRecentEvents 获取最近事件（用于UserMessage）
func (s *GameState) GetRecentEvents(playerID int) string {
	var sb strings.Builder

	currentPlayer := s.GetPlayer(playerID)
	if currentPlayer == nil {
		return ""
	}

	// 按回合分组显示事件
	sb.WriteString("=== 历史事件回顾 ===\n\n")

	eventsByRound := make(map[int][]GameEvent)
	for _, event := range s.History {
		if s.isPublicEvent(event, currentPlayer) {
			eventsByRound[event.Round] = append(eventsByRound[event.Round], event)
		}
	}

	// 只显示最近N回合的事件，避免上下文过长
	startRound := s.CurrentRound - 10
	if startRound < 1 {
		startRound = 1
	}

	for round := startRound; round <= s.CurrentRound; round++ {
		events := eventsByRound[round]
		if len(events) == 0 {
			continue
		}

		sb.WriteString(fmt.Sprintf("【第%d回合】\n", round))

		// 分类显示事件
		nightEvents := []GameEvent{}
		daySpeeches := []GameEvent{}
		voteEvents := []GameEvent{}
		otherEvents := []GameEvent{}

		for _, event := range events {
			switch event.Phase {
			case PhaseNight:
				nightEvents = append(nightEvents, event)
			case PhaseDay:
				if event.Type == "speech" {
					daySpeeches = append(daySpeeches, event)
				} else {
					otherEvents = append(otherEvents, event)
				}
			case PhaseVoting:
				voteEvents = append(voteEvents, event)
			default:
				otherEvents = append(otherEvents, event)
			}
		}

		// 显示夜晚事件
		if len(nightEvents) > 0 {
			sb.WriteString("  夜晚阶段:\n")
			for _, event := range nightEvents {
				if action, ok := event.Details.(Action); ok {
					sb.WriteString(fmt.Sprintf("    - %s\n", action.String()))
				} else {
					sb.WriteString(fmt.Sprintf("    - %s\n", event.Message))
				}
			}
		}

		// 显示白天发言（简化显示）
		if len(daySpeeches) > 0 {
			sb.WriteString("  白天发言:\n")
			for _, event := range daySpeeches {
				if action, ok := event.Details.(Action); ok {
					// 限制发言长度，避免上下文过长
					content := action.Content
					if len(content) > 1000 {
						content = content[:1000] + "..."
					}
					sb.WriteString(fmt.Sprintf("    - 玩家%d: %s\n", action.PlayerID, content))
				}
			}
		}

		// 显示投票事件
		if len(voteEvents) > 0 {
			sb.WriteString("  投票阶段:\n")
			for _, event := range voteEvents {
				sb.WriteString(fmt.Sprintf("    - %s\n", event.Message))
			}
		}

		// 显示其他事件
		for _, event := range otherEvents {
			sb.WriteString(fmt.Sprintf("  - %s\n", event.Message))
		}

		sb.WriteString("\n")
	}

	return sb.String()
}

// GetPublicInfo 获取公开信息（供AI使用）- 保留用于向后兼容
func (s *GameState) GetPublicInfo(playerID int) string {
	var sb strings.Builder

	currentPlayer := s.GetPlayer(playerID)
	if currentPlayer == nil {
		return ""
	}

	sb.WriteString(fmt.Sprintf("=== 游戏状态 ===\n"))
	sb.WriteString(fmt.Sprintf("回合: %d, 阶段: %s\n", s.CurrentRound, s.CurrentPhase))

	// 如果是狼人，显示队友信息
	if currentPlayer.Role == RoleWerewolf {
		sb.WriteString(fmt.Sprintf("\n你的身份: %s\n", currentPlayer.Role))
		sb.WriteString(fmt.Sprintf("狼人队友:\n"))
		werewolves := s.GetAlivePlayersByRole(RoleWerewolf)
		for _, w := range werewolves {
			if w.ID != playerID {
				sb.WriteString(fmt.Sprintf("- 玩家%d (%s) [狼人]\n", w.ID, w.Name))
			} else {
				sb.WriteString(fmt.Sprintf("- 玩家%d (%s) [你自己]\n", w.ID, w.Name))
			}
		}
		// 也显示已死亡的狼人队友
		for _, p := range s.Players {
			if !p.IsAlive() && p.Role == RoleWerewolf {
				sb.WriteString(fmt.Sprintf("- 玩家%d (%s) [已死亡]\n", p.ID, p.Name))
			}
		}
	} else {
		sb.WriteString(fmt.Sprintf("\n你的身份: %s\n", currentPlayer.Role))
	}

	sb.WriteString(fmt.Sprintf("\n存活玩家:\n"))
	for _, p := range s.GetAlivePlayers() {
		if p.ID == playerID {
			sb.WriteString(fmt.Sprintf("- 玩家%d (%s) [你自己]\n", p.ID, p.Name))
		} else if currentPlayer.Role == RoleWerewolf && p.Role == RoleWerewolf {
			sb.WriteString(fmt.Sprintf("- 玩家%d (%s) [狼人队友]\n", p.ID, p.Name))
		} else {
			sb.WriteString(fmt.Sprintf("- 玩家%d (%s)\n", p.ID, p.Name))
		}
	}

	sb.WriteString(fmt.Sprintf("\n已出局玩家:\n"))
	for _, p := range s.Players {
		if !p.IsAlive() {
			sb.WriteString(fmt.Sprintf("- 玩家%d (%s)\n", p.ID, p.Name))
		}
	}

	// 如果是预言家，显示历史查验记录
	if currentPlayer.Role == RoleSeer {
		sb.WriteString(fmt.Sprintf("\n你的查验记录:\n"))
		hasChecks := false
		// 从历史事件中找出预言家的查验记录
		for _, event := range s.History {
			if event.Type == "check" {
				if action, ok := event.Details.(Action); ok {
					if action.PlayerID == playerID {
						target := s.GetPlayer(action.TargetID)
						if target != nil {
							sb.WriteString(fmt.Sprintf("- 第%d回合: 查验玩家%d(%s) -> %s\n",
								event.Round, target.ID, target.Name, action.Content))
							hasChecks = true
						}
					}
				}
			}
		}
		if !hasChecks {
			sb.WriteString("- 暂无查验记录\n")
		}
	}

	// 最近的公开事件（根据角色过滤）
	sb.WriteString(fmt.Sprintf("\n最近事件:\n"))
	start := len(s.History) - 100 // 避免上下文过长
	if start < 0 {
		start = 0
	}
	start = 0
	for _, event := range s.History[start:] {
		// 过滤事件：只显示公开信息
		if s.isPublicEvent(event, currentPlayer) {
			sb.WriteString(fmt.Sprintf("- %s\n", event.Message))
		}
	}

	return sb.String()
}

// isPublicEvent 判断事件是否对该玩家公开
func (s *GameState) isPublicEvent(event GameEvent, player *Player) bool {
	// 游戏开始/结束事件对所有人公开
	if event.Type == "game_start" || event.Type == "game_over" {
		return true
	}

	// 死亡事件对所有人公开
	if event.Type == "death" || event.Type == "night_result" {
		return true
	}

	// 投票相关事件对所有人公开
	if event.Type == "vote_result" || event.Type == "speech" || event.Type == "vote_details" {
		return true
	}

	// 猎人开枪事件对所有人公开
	if event.Type == "hunter_shoot" || event.Type == "hunter_skill" {
		return true
	}

	// 狼人可以看到狼人杀人事件
	if event.Type == "kill" && player.Role == RoleWerewolf {
		return true
	}

	// 预言家可以看到自己的查验事件
	if event.Type == "check" && player.Role == RoleSeer {
		if action, ok := event.Details.(Action); ok {
			return action.PlayerID == player.ID
		}
	}

	// 守卫可以看到自己的保护事件
	if event.Type == "protect" && player.Role == RoleGuard {
		if action, ok := event.Details.(Action); ok {
			return action.PlayerID == player.ID
		}
	}

	// 女巫可以看到自己的救人/毒杀事件
	if (event.Type == "save" || event.Type == "poison") && player.Role == RoleWitch {
		if action, ok := event.Details.(Action); ok {
			return action.PlayerID == player.ID
		}
	}

	// 默认不公开
	return false
}

func (s *GameState) String() string {
	return fmt.Sprintf("回合%d - %s - 存活: 好人%d vs 狼人%d",
		s.CurrentRound,
		s.CurrentPhase,
		len(s.GetAlivePlayersByCamp(CampGood)),
		len(s.GetAlivePlayersByCamp(CampEvil)))
}
