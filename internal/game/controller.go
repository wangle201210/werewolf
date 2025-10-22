package game

import (
	"context"
	"fmt"
	"log"
	"strings"
)

// AIAgent AI代理接口
type AIAgent interface {
	DecideNightAction(ctx context.Context, state *GameState) (*Action, error)
	Speak(ctx context.Context, state *GameState) (string, error)
	Vote(ctx context.Context, state *GameState) (int, error)
	ShootAsHunter(ctx context.Context, state *GameState) (int, error)
}

// Controller 游戏控制器
type Controller struct {
	Engine *Engine
	Agents map[int]AIAgent // playerID -> agent
}

// NewController 创建游戏控制器
func NewController(engine *Engine) *Controller {
	return &Controller{
		Engine: engine,
		Agents: make(map[int]AIAgent),
	}
}

// RegisterAgent 注册AI代理
func (c *Controller) RegisterAgent(playerID int, agent AIAgent) {
	c.Agents[playerID] = agent
}

// Run 运行游戏
func (c *Controller) Run(ctx context.Context) error {
	log.Println("=== 游戏开始 ===")
	c.printPlayers()

	for !c.Engine.State.IsGameOver {
		if err := c.runRound(ctx); err != nil {
			return err
		}

		if c.Engine.CheckGameOver() {
			break
		}
	}

	c.printGameResult()
	return nil
}

// runRound 运行一个完整回合
func (c *Controller) runRound(ctx context.Context) error {
	log.Printf("\n=== 第%d回合开始 ===\n", c.Engine.State.CurrentRound)

	// 夜晚阶段
	if err := c.runNightPhase(ctx); err != nil {
		return err
	}

	// 检查游戏是否结束
	if c.Engine.CheckGameOver() {
		return nil
	}

	// 白天阶段
	if err := c.runDayPhase(ctx); err != nil {
		return err
	}

	// 检查游戏是否结束
	if c.Engine.CheckGameOver() {
		return nil
	}

	// 投票阶段
	if err := c.runVotingPhase(ctx); err != nil {
		return err
	}

	return nil
}

// runNightPhase 运行夜晚阶段
func (c *Controller) runNightPhase(ctx context.Context) error {
	log.Println("\n--- 夜晚降临 ---")
	c.Engine.State.CurrentPhase = PhaseNight

	// 按角色顺序执行行动
	roleOrder := []RoleType{RoleWerewolf, RoleSeer, RoleGuard, RoleWitch}

	for _, role := range roleOrder {
		if role == RoleWerewolf {
			// 狼人需要协商统一目标
			if err := c.handleWerewolvesKill(ctx); err != nil {
				log.Printf("处理狼人杀人失败: %v", err)
			}
		} else {
			// 其他角色独立行动
			players := c.Engine.State.GetAlivePlayersByRole(role)
			for _, player := range players {
				agent, ok := c.Agents[player.ID]
				if !ok {
					log.Printf("警告: 玩家%d没有注册AI代理", player.ID)
					continue
				}

				log.Printf("%s(玩家%d)正在行动...", player.Role, player.ID)

				action, err := agent.DecideNightAction(ctx, c.Engine.State)
				if err != nil {
					log.Printf("玩家%d行动失败: %v", player.ID, err)
					continue
				}

				if action == nil {
					log.Printf("%s(玩家%d)选择不行动", player.Role, player.ID)
					continue
				}

				if err := c.Engine.ProcessNightAction(*action); err != nil {
					log.Printf("处理玩家%d的行动失败: %v", player.ID, err)
					continue
				}

				// 输出行动详细日志
				c.logNightAction(player, action)
			}
		}
	}

	// 解析夜晚结果
	deadPlayers := c.Engine.ResolveNight()
	if len(deadPlayers) == 0 {
		log.Println("昨晚是平安夜，没有人死亡")
	} else {
		for _, playerID := range deadPlayers {
			player := c.Engine.State.GetPlayer(playerID)
			log.Printf("玩家%d(%s)昨晚死亡了", playerID, player.Name)
		}
	}

	// 处理猎人开枪（如果有猎人死亡）
	for _, playerID := range deadPlayers {
		player := c.Engine.State.GetPlayer(playerID)
		if player.Role == RoleHunter {
			log.Println("\n--- 猎人技能触发 ---")
			if err := c.handleHunterShoot(ctx, playerID); err != nil {
				log.Printf("处理猎人技能失败: %v", err)
			}

			// 猎人开枪后，立即检查游戏是否结束
			if c.Engine.CheckGameOver() {
				return nil
			}
		}
	}

	c.Engine.State.NextPhase()
	return nil
}

// runDayPhase 运行白天阶段
func (c *Controller) runDayPhase(ctx context.Context) error {
	log.Println("\n--- 白天讨论 ---")
	c.Engine.State.CurrentPhase = PhaseDay

	alivePlayers := c.Engine.State.GetAlivePlayers()
	log.Printf("存活玩家数: %d", len(alivePlayers))

	// 所有存活玩家发言
	for i, player := range alivePlayers {
		agent, ok := c.Agents[player.ID]
		if !ok {
			continue
		}

		log.Printf("\n[发言 %d/%d] 玩家%d(%s, 实际身份: %s)正在思考...",
			i+1, len(alivePlayers), player.ID, player.Name, player.Role)

		speech, err := agent.Speak(ctx, c.Engine.State)
		if err != nil {
			log.Printf("❌ 玩家%d发言失败: %v", player.ID, err)
			continue
		}

		log.Printf("💬 玩家%d发言: %s", player.ID, speech)

		// 记录发言
		action := Action{
			PlayerID: player.ID,
			Type:     ActionSpeak,
			Content:  speech,
		}
		c.Engine.State.AddEvent("speech", fmt.Sprintf("玩家%d发言", player.ID), action)
	}

	c.Engine.State.NextPhase()
	return nil
}

// runVotingPhase 运行投票阶段
func (c *Controller) runVotingPhase(ctx context.Context) error {
	log.Println("\n--- 投票阶段 ---")
	c.Engine.State.CurrentPhase = PhaseVoting

	// 第一轮投票
	result := c.conductVoting(ctx, nil)

	// 处理平票情况
	tieRound := 1
	for result.IsTie && tieRound <= 2 {
		log.Printf("\n出现平票！得票相同的玩家: %v", result.TiedPlayers)
		log.Println("平票玩家将进行额外发言，然后再次投票")

		// 平票玩家发言
		for _, playerID := range result.TiedPlayers {
			player := c.Engine.State.GetPlayer(playerID)
			agent, ok := c.Agents[playerID]
			if !ok || !player.IsAlive() {
				continue
			}

			speech, err := agent.Speak(ctx, c.Engine.State)
			if err != nil {
				log.Printf("玩家%d发言失败: %v", playerID, err)
				continue
			}

			log.Printf("玩家%d(%s)额外发言: %s", playerID, player.Name, speech)
		}

		// 再次投票
		log.Printf("\n第%d轮重新投票", tieRound+1)
		result = c.conductVoting(ctx, nil)
		tieRound++
	}

	// 处理投票结果
	if result.IsTie {
		// 两次投票后仍然平票，无人出局
		log.Println("两轮投票后仍然平票，本轮无人出局")
		c.Engine.State.AddEvent("vote_result", "投票平局，无人出局", nil)
	} else if result.EliminatedID > 0 {
		// 有人出局
		player := c.Engine.EliminatePlayer(result.EliminatedID)
		log.Printf("投票结果: 玩家%d被投票出局，身份是%s", result.EliminatedID, player.Role)

		// 如果是猎人，触发技能
		if player.Role == RoleHunter {
			log.Println("\n--- 猎人技能触发 ---")
			if err := c.handleHunterShoot(ctx, result.EliminatedID); err != nil {
				log.Printf("处理猎人技能失败: %v", err)
			}

			// 猎人开枪后，立即检查游戏是否结束
			if c.Engine.CheckGameOver() {
				return nil
			}
		}
	} else {
		log.Println("投票结果: 本轮无人出局")
	}

	c.Engine.State.NextPhase()
	return nil
}

// conductVoting 执行一轮投票
func (c *Controller) conductVoting(ctx context.Context, restrictedVoters []int) VoteResult {
	alivePlayers := c.Engine.State.GetAlivePlayers()

	// 清空之前的投票
	c.Engine.State.DayVotes = make(map[int]int)

	// 所有存活玩家投票（或仅限指定玩家）
	for _, player := range alivePlayers {
		// 如果有限制投票者列表，检查是否在列表中
		if restrictedVoters != nil {
			found := false
			for _, id := range restrictedVoters {
				if player.ID == id {
					found = true
					break
				}
			}
			if !found {
				continue
			}
		}

		agent, ok := c.Agents[player.ID]
		if !ok {
			continue
		}

		targetID, err := agent.Vote(ctx, c.Engine.State)
		if err != nil {
			log.Printf("❌ 玩家%d投票失败: %v", player.ID, err)
			continue
		}

		if err := c.Engine.ProcessVote(player.ID, targetID); err != nil {
			log.Printf("❌ 处理玩家%d的投票失败: %v", player.ID, err)
			continue
		}

		target := c.Engine.State.GetPlayer(targetID)
		log.Printf("🗳️  玩家%d(%s, %s) 投票给 玩家%d(%s, %s)",
			player.ID, player.Name, player.Role,
			targetID, target.Name, target.Role)
	}

	// 解析投票结果
	result := c.Engine.ResolveVoting()

	// 输出投票统计
	log.Println("\n--- 投票统计 ---")
	voteCount := make(map[int]int)
	for _, targetID := range c.Engine.State.DayVotes {
		voteCount[targetID]++
	}
	for playerID, count := range voteCount {
		player := c.Engine.State.GetPlayer(playerID)
		log.Printf("玩家%d(%s, %s): %d票", playerID, player.Name, player.Role, count)
	}

	// 记录详细票型到历史事件
	c.recordVoteDetails()

	return result
}

// handleWerewolvesKill 处理狼人杀人（多个狼人投票统一目标）
func (c *Controller) handleWerewolvesKill(ctx context.Context) error {
	werewolves := c.Engine.State.GetAlivePlayersByRole(RoleWerewolf)
	if len(werewolves) == 0 {
		return nil
	}

	log.Println("\n🐺 狼人开始协商杀人目标...")
	log.Printf("存活狼人数: %d", len(werewolves))

	// 收集每个狼人的投票
	votes := make(map[int]int) // targetID -> count
	for _, wolf := range werewolves {
		agent, ok := c.Agents[wolf.ID]
		if !ok {
			log.Printf("⚠️  警告: 狼人%d没有注册AI代理", wolf.ID)
			continue
		}

		log.Printf("🐺 狼人%d正在思考目标...", wolf.ID)

		action, err := agent.DecideNightAction(ctx, c.Engine.State)
		if err != nil {
			log.Printf("❌ 狼人%d选择失败: %v", wolf.ID, err)
			continue
		}

		if action == nil || action.Type != ActionKill {
			log.Printf("⚠️  狼人%d没有选择有效目标", wolf.ID)
			continue
		}

		target := c.Engine.State.GetPlayer(action.TargetID)
		log.Printf("✓ 狼人%d选择杀死玩家%d(%s, %s)", wolf.ID, action.TargetID, target.Name, target.Role)
		votes[action.TargetID]++
	}

	// 找出得票最多的目标
	if len(votes) == 0 {
		log.Println("❌ 狼人未能达成一致，今晚不杀人")
		return nil
	}

	// 输出狼人投票统计
	log.Println("\n--- 狼人投票统计 ---")
	for targetID, count := range votes {
		target := c.Engine.State.GetPlayer(targetID)
		log.Printf("玩家%d(%s, %s): %d票", targetID, target.Name, target.Role, count)
	}

	maxVotes := 0
	targetID := -1
	for id, count := range votes {
		if count > maxVotes {
			maxVotes = count
			targetID = id
		}
	}
	// 执行杀人
	killAction := Action{
		PlayerID: werewolves[0].ID, // 使用第一个狼人的ID作为代表
		Type:     ActionKill,
		TargetID: targetID,
	}

	if err := c.Engine.ProcessNightAction(killAction); err != nil {
		return err
	}

	target := c.Engine.State.GetPlayer(targetID)
	log.Printf("\n🎯 狼人统一目标: 玩家%d(%s, %s)", targetID, target.Name, target.Role)

	return nil
}

// handleHunterShoot 处理猎人开枪
func (c *Controller) handleHunterShoot(ctx context.Context, hunterID int) error {
	log.Printf("猎人%d可以开枪带走一名玩家", hunterID)

	agent, ok := c.Agents[hunterID]
	if !ok {
		return fmt.Errorf("猎人没有AI代理")
	}

	targetID, err := agent.ShootAsHunter(ctx, c.Engine.State)
	if err != nil {
		return err
	}

	if err := c.Engine.ProcessHunterShoot(hunterID, targetID); err != nil {
		return err
	}

	target := c.Engine.State.GetPlayer(targetID)
	log.Printf("猎人%d开枪带走了玩家%d，身份是%s", hunterID, targetID, target.Role)

	return nil
}

// recordVoteDetails 记录投票详情到历史事件
func (c *Controller) recordVoteDetails() {
	// 构建票型信息字符串
	var voteDetails strings.Builder
	voteDetails.WriteString("投票详情:\n")

	// 统计每个玩家投给了谁
	for voterID, targetID := range c.Engine.State.DayVotes {
		voter := c.Engine.State.GetPlayer(voterID)
		target := c.Engine.State.GetPlayer(targetID)
		if voter != nil && target != nil {
			voteDetails.WriteString(fmt.Sprintf("- 玩家%d 投给 玩家%d\n", voterID, targetID))
		}
	}

	// 统计票数
	voteCount := make(map[int]int)
	for _, targetID := range c.Engine.State.DayVotes {
		voteCount[targetID]++
	}

	voteDetails.WriteString("\n票数统计:\n")
	for playerID, count := range voteCount {
		player := c.Engine.State.GetPlayer(playerID)
		if player != nil {
			voteDetails.WriteString(fmt.Sprintf("- 玩家%d: %d票\n", playerID, count))
		}
	}

	// 记录到历史事件
	c.Engine.State.AddEvent("vote_details", voteDetails.String(), c.Engine.State.DayVotes)
}

// logNightAction 记录夜间行动的详细日志
func (c *Controller) logNightAction(player *Player, action *Action) {
	target := c.Engine.State.GetPlayer(action.TargetID)
	if target == nil {
		return
	}

	switch action.Type {
	case ActionCheck:
		// 预言家查验结果
		log.Printf("✓ 预言家%d查验玩家%d: %s (实际身份: %s)",
			player.ID, target.ID, action.Content, target.Role)

	case ActionProtect:
		// 守卫保护
		log.Printf("✓ 守卫%d选择保护玩家%d", player.ID, target.ID)

	case ActionSave:
		// 女巫救人
		log.Printf("✓ 女巫%d使用解药救了玩家%d", player.ID, target.ID)

	case ActionPoison:
		// 女巫毒杀
		log.Printf("✓ 女巫%d使用毒药毒杀玩家%d", player.ID, target.ID)

	default:
		log.Printf("✓ %s(玩家%d)对玩家%d执行了%s",
			player.Role, player.ID, target.ID, action.Type)
	}
}

// printPlayers 打印玩家信息
func (c *Controller) printPlayers() {
	log.Println("\n玩家信息:")
	for _, player := range c.Engine.State.Players {
		log.Printf("- %s", player)
	}
	log.Println()
}

// printGameResult 打印游戏结果
func (c *Controller) printGameResult() {
	log.Println("\n=== 游戏结束 ===")
	log.Printf("获胜阵营: %s", c.Engine.State.Winner)

	log.Println("\n最终玩家状态:")
	for _, player := range c.Engine.State.Players {
		status := "存活"
		if !player.IsAlive() {
			status = "死亡"
		}
		log.Printf("- 玩家%d(%s) - %s [%s]", player.ID, player.Name, player.Role, status)
	}

	log.Printf("\n总回合数: %d", c.Engine.State.CurrentRound)
}
