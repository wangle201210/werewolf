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
		response, err := a.chat(ctx, promptMsg)
		if err != nil {
			return nil, err
		}

		response = strings.TrimSpace(strings.ToLower(response))

		// 如果不是 "no" 或 "skip"，则认为是使用解药
		if response != "no" && response != "skip" {
			targetID := killedPlayerID // 默认救被刀的人

			// 尝试解析数字
			if id, err := strconv.Atoi(response); err == nil {
				targetID = id
			}

			return &game.Action{
				PlayerID: a.player.ID,
				Type:     game.ActionSave,
				TargetID: targetID,
			}, nil
		}
	}

	// 第二步：询问是否使用毒药
	if canPoison {
		promptMsg := GetWitchPoisonPrompt(a.systemPrompt, staticInfo, recentEvents, a.player.ID)
		response, err := a.chat(ctx, promptMsg)
		if err != nil {
			return nil, err
		}

		response = strings.TrimSpace(strings.ToLower(response))

		// 如果不是 "no" 或 "skip"，则认为是使用毒药
		if response != "no" && response != "skip" {
			// 尝试解析数字
			targetID, err := strconv.Atoi(response)
			if err != nil {
				return nil, fmt.Errorf("invalid poison target: %s", response)
			}

			return &game.Action{
				PlayerID: a.player.ID,
				Type:     game.ActionPoison,
				TargetID: targetID,
			}, nil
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
	response, err := a.chat(ctx, promptMessages)
	if err != nil {
		return 0, err
	}

	// 尝试解析数字
	response = strings.TrimSpace(response)
	targetID, err := strconv.Atoi(response)
	if err != nil {
		// 如果不是纯数字，尝试提取第一个数字
		for _, word := range strings.Fields(response) {
			if id, err := strconv.Atoi(word); err == nil {
				targetID = id
				break
			}
		}
	}

	// 验证目标玩家
	target := state.GetPlayer(targetID)
	if target == nil || !target.IsAlive() {
		// 如果目标无效，随机选择一个存活的玩家
		alivePlayers := state.GetAlivePlayers()
		for _, p := range alivePlayers {
			if p.ID != a.player.ID {
				return p.ID, nil
			}
		}
		return 0, fmt.Errorf("no valid target found")
	}

	return targetID, nil
}
