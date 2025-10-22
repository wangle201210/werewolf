package agent

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
	"github.com/wangle201210/werewolf/internal/game"
)

// Agent AI代理
type Agent struct {
	llm          model.ChatModel
	player       *game.Player
	systemPrompt string // 根据游戏配置生成的系统提示词
}

// NewAgent 创建新的AI代理
func NewAgent(llm model.ChatModel, player *game.Player, systemPrompt string) *Agent {
	return &Agent{
		llm:          llm,
		player:       player,
		systemPrompt: systemPrompt,
	}
}

// DecideNightAction 决定夜间行动
func (a *Agent) DecideNightAction(ctx context.Context, state *game.GameState) (*game.Action, error) {
	staticInfo := state.GetStaticInfo(a.player.ID)
	recentEvents := state.GetRecentEvents(a.player.ID)

	switch a.player.Role {
	case game.RoleWerewolf:
		promptMsg := GetNightActionPrompt(a.player.Role, a.systemPrompt, staticInfo, recentEvents, false, false, -1, -1, a.player.ID)
		targetID, err := a.askForTarget(ctx, promptMsg, state)
		if err != nil {
			return nil, err
		}
		return &game.Action{
			PlayerID: a.player.ID,
			Type:     game.ActionKill,
			TargetID: targetID,
		}, nil

	case game.RoleSeer:
		promptMsg := GetNightActionPrompt(a.player.Role, a.systemPrompt, staticInfo, recentEvents, false, false, -1, -1, a.player.ID)
		targetID, err := a.askForTarget(ctx, promptMsg, state)
		if err != nil {
			return nil, err
		}
		return &game.Action{
			PlayerID: a.player.ID,
			Type:     game.ActionCheck,
			TargetID: targetID,
		}, nil

	case game.RoleGuard:
		promptMsg := GetNightActionPrompt(a.player.Role, a.systemPrompt, staticInfo, recentEvents, false, false, a.player.LastProtectID, -1, a.player.ID)
		targetID, err := a.askForTarget(ctx, promptMsg, state)
		if err != nil {
			return nil, err
		}
		return &game.Action{
			PlayerID: a.player.ID,
			Type:     game.ActionProtect,
			TargetID: targetID,
		}, nil

	case game.RoleWitch:
		// 女巫的决策分为两个阶段：先问解药，再问毒药
		return a.decideWitchAction(ctx, state, staticInfo, recentEvents)

	default:
		return nil, nil
	}
}

// decideWitchAction 女巫的决策逻辑（分两步：先解药，再毒药）
func (a *Agent) decideWitchAction(ctx context.Context, state *game.GameState, staticInfo, recentEvents string) (*game.Action, error) {
	killedPlayerID := state.KilledPlayerID
	canAntidote := a.player.CanUseAntidote()
	canPoison := a.player.CanUsePoison()

	// 第一步：询问是否使用解药
	if canAntidote && killedPlayerID > 0 {
		promptMsg := GetWitchAntidotePrompt(a.systemPrompt, staticInfo, recentEvents, killedPlayerID, a.player.ID)
		targetID, err := a.askForTargetWithRetry(ctx, promptMsg, state, 3)
		if err != nil {
			return nil, err
		}

		// 如果返回的目标ID > 0，表示要使用解药
		if targetID > 0 {
			// 验证目标是否是被刀的玩家
			if targetID == killedPlayerID {
				return &game.Action{
					PlayerID: a.player.ID,
					Type:     game.ActionSave,
					TargetID: targetID,
				}, nil
			}
			// 如果目标不是被刀的玩家，记录警告但仍然尝试救
			fmt.Printf("警告: 女巫%d尝试救玩家%d，但被刀的是玩家%d\n", a.player.ID, targetID, killedPlayerID)
			return &game.Action{
				PlayerID: a.player.ID,
				Type:     game.ActionSave,
				TargetID: killedPlayerID, // 强制救被刀的人
			}, nil
		}
	}

	// 第二步：询问是否使用毒药
	if canPoison {
		promptMsg := GetWitchPoisonPrompt(a.systemPrompt, staticInfo, recentEvents, a.player.ID)
		targetID, err := a.askForTargetWithRetry(ctx, promptMsg, state, 3)
		if err != nil {
			return nil, err
		}

		// 如果返回的目标ID > 0，表示要使用毒药
		if targetID > 0 {
			target := state.GetPlayer(targetID)
			if target != nil && target.IsAlive() {
				return &game.Action{
					PlayerID: a.player.ID,
					Type:     game.ActionPoison,
					TargetID: targetID,
				}, nil
			}
		}
	}

	// 两个都不使用
	return nil, nil
}

// Speak 白天发言
func (a *Agent) Speak(ctx context.Context, state *game.GameState) (string, error) {
	staticInfo := state.GetStaticInfo(a.player.ID)
	recentEvents := state.GetRecentEvents(a.player.ID)
	promptMsg := GetDaySpeechPrompt(a.systemPrompt, a.player.Role.String(), staticInfo, recentEvents)

	speech, err := a.chat(ctx, promptMsg)
	if err != nil {
		return "", err
	}

	return speech, nil
}

// Vote 投票
func (a *Agent) Vote(ctx context.Context, state *game.GameState) (int, error) {
	staticInfo := state.GetStaticInfo(a.player.ID)
	recentEvents := state.GetRecentEvents(a.player.ID)
	promptMsg := GetVotePrompt(a.systemPrompt, a.player.Role.String(), staticInfo, recentEvents)

	return a.askForTarget(ctx, promptMsg, state)
}

// ShootAsHunter 猎人开枪
func (a *Agent) ShootAsHunter(ctx context.Context, state *game.GameState) (int, error) {
	staticInfo := state.GetStaticInfo(a.player.ID)
	recentEvents := state.GetRecentEvents(a.player.ID)
	promptMsg := GetHunterShootPrompt(a.systemPrompt, staticInfo, recentEvents)

	return a.askForTarget(ctx, promptMsg, state)
}

// chat 与LLM对话
func (a *Agent) chat(ctx context.Context, promptMessages PromptMessages) (string, error) {
	messages := []*schema.Message{
		schema.SystemMessage(promptMessages.SystemMessage),
		schema.UserMessage(promptMessages.UserMessage),
	}

	resp, err := a.llm.Generate(ctx, messages)
	if err != nil {
		return "", fmt.Errorf("LLM generate error: %w", err)
	}

	if resp == nil {
		return "", fmt.Errorf("empty response from LLM")
	}

	// Eino's Generate returns *schema.Message directly
	content := resp.Content
	return content, nil
}

// askForTarget 询问目标玩家ID
func (a *Agent) askForTarget(ctx context.Context, promptMessages PromptMessages, state *game.GameState) (int, error) {
	return a.askForTargetWithRetry(ctx, promptMessages, state, 1)
}

// askForTargetWithRetry 询问目标玩家ID（带重试机制）
func (a *Agent) askForTargetWithRetry(ctx context.Context, promptMessages PromptMessages, state *game.GameState, maxRetries int) (int, error) {
	var lastErr error

	for attempt := 0; attempt < maxRetries; attempt++ {
		response, err := a.chat(ctx, promptMessages)
		if err != nil {
			lastErr = err
			continue
		}

		// 解析响应，提取数字
		targetID, parseErr := a.parseTargetID(response)
		if parseErr != nil {
			lastErr = parseErr
			continue
		}

		// 允许返回0表示不行动/弃票
		if targetID == 0 {
			return 0, nil
		}

		// 验证目标玩家
		target := state.GetPlayer(targetID)
		if target != nil && target.IsAlive() {
			return targetID, nil
		}

		// 目标无效，记录错误并重试
		lastErr = fmt.Errorf("invalid target: player %d is not alive or does not exist", targetID)
	}

	// 所有重试都失败，返回错误
	if lastErr != nil {
		return 0, fmt.Errorf("failed to get valid target after %d attempts: %w", maxRetries, lastErr)
	}

	return 0, fmt.Errorf("failed to get valid target after %d attempts", maxRetries)
}

// parseTargetID 从LLM响应中解析目标ID
func (a *Agent) parseTargetID(response string) (int, error) {
	response = strings.TrimSpace(response)

	// 移除常见的标点符号和前缀
	response = strings.TrimPrefix(response, "玩家")
	response = strings.TrimPrefix(response, "Player")
	response = strings.Trim(response, ".,;:!?。，；：！？")

	// 尝试直接解析为数字
	if targetID, err := strconv.Atoi(response); err == nil {
		return targetID, nil
	}

	// 尝试提取第一个数字
	for _, word := range strings.Fields(response) {
		// 清理单词
		word = strings.Trim(word, ".,;:!?。，；：！？")
		if id, err := strconv.Atoi(word); err == nil {
			return id, nil
		}
	}

	return 0, fmt.Errorf("could not parse target ID from response: %s", response)
}
