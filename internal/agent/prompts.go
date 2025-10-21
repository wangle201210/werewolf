package agent

import (
	"fmt"
	"strings"

	"github.com/wangle201210/werewolf/internal/game"
)

// PromptMessages 包含系统消息和用户消息
type PromptMessages struct {
	SystemMessage string
	UserMessage   string
}

// roleDescriptions 角色描述映射
var roleDescriptions = map[game.RoleType]string{
	game.RoleWerewolf: "狼人：夜晚选择一名玩家杀死，目标是消灭所有好人，注意发言时要隐藏自己狼人的身份，一旦暴露很容易被好人发现",
	game.RoleSeer:     "预言家：夜晚查验一名玩家的身份（好人/狼人阵营），发言时需要选择合适的时机再暴露自己的身份，一旦暴露很容易被狼人晚上杀死",
	game.RoleGuard:    "守卫：夜晚保护一名玩家，但不能连续两晚保护同一人",
	game.RoleWitch:    "女巫：拥有一瓶解药（救人）和一瓶毒药（杀人），每种只能使用一次",
	game.RoleHunter:   "猎人：死亡时可以开枪带走一名玩家",
	game.RoleVillager: "村民：白天参与讨论和投票",
}

// GetSystemPrompt 根据游戏中实际存在的角色动态生成系统提示词
func GetSystemPrompt(roles []game.RoleType) string {
	var sb strings.Builder

	sb.WriteString("你是一个狼人杀游戏的AI玩家。你需要根据游戏状态和你的角色来做出合理的决策。\n\n")
	sb.WriteString("本局游戏中的角色：\n")

	// 只列出本局游戏中实际存在的角色
	for i, role := range roles {
		if desc, ok := roleDescriptions[role]; ok {
			sb.WriteString(fmt.Sprintf("%d. %s\n", i+1, desc))
		}
	}

	sb.WriteString("\n获胜条件：\n")
	sb.WriteString("- 好人阵营：消灭所有狼人\n")
	sb.WriteString("- 狼人阵营：好人数量 <= 狼人数量\n")
	sb.WriteString("\n你需要：\n")
	sb.WriteString("1. 仔细分析当前游戏状态\n")
	sb.WriteString("2. 根据你的角色采取合适的策略\n")
	sb.WriteString("3. 在白天的发言中隐藏或暴露你的身份（根据策略）\n")
	sb.WriteString("4. 做出符合逻辑和策略的决策\n")
	sb.WriteString("5. 发言过程中，仅返回发言的具体内容即可，不要添加其他的任何描述\n")
	sb.WriteString("6. 发言的尽量依据‘最近事件’中的信息\n")

	return sb.String()
}

// GetNightActionPrompt 获取夜间行动提示词
func GetNightActionPrompt(role game.RoleType, systemPrompt, staticInfo, recentEvents string, canUsePoison, canUseAntidote bool, lastProtectID, killedPlayerID, playerID int) PromptMessages {
	// SystemMessage: 包含系统规则 + 静态游戏状态
	var sysMsg strings.Builder
	sysMsg.WriteString(systemPrompt)
	sysMsg.WriteString("\n\n")
	sysMsg.WriteString(staticInfo)

	// UserMessage: 只包含最近事件和当前行动请求
	var userMsg string

	switch role {
	case game.RoleWerewolf:
		sysMsg.WriteString(`

你是狼人。夜晚所有狼人会独立选择目标，然后系统会统计得票最多的目标作为最终杀人对象。
因此，你应该尽量与狼人队友达成默契，选择同一个目标，以确保杀人成功。
请只返回目标玩家的ID（数字），不要有其他内容。
例如：3

策略建议：
1. 优先杀死威胁最大的神职（如预言家、女巫等）
2. 避免选择可能被守卫保护的目标
3. 考虑狼人队友可能的选择，尽量统一目标
4. 避免杀死自己的队友`)

		userMsg = fmt.Sprintf(`%s

请选择一名玩家在今晚杀死。
请只返回目标玩家的ID（数字），不要有其他内容。
例如：3`, recentEvents)

	case game.RoleSeer:
		sysMsg.WriteString("\n\n你是预言家。请选择一名玩家查验其身份。")

		userMsg = fmt.Sprintf(`%s

请只返回目标玩家的ID（数字），不要有其他内容。
例如：3`, recentEvents)

	case game.RoleGuard:
		sysMsg.WriteString("\n\n你是守卫。请选择一名玩家进行保护。")
		if lastProtectID > 0 {
			sysMsg.WriteString(fmt.Sprintf("\n注意：你上次保护的是玩家%d，不能连续保护同一人。", lastProtectID))
		}

		userMsg = fmt.Sprintf(`%s

请只返回目标玩家的ID（数字），不要有其他内容。
例如：3`, recentEvents)

	case game.RoleWitch:
		sysMsg.WriteString(`

你是女巫。

重要提示：
1. 女巫的解药和毒药都是一次性的，使用后不能再使用
2. 如果你自己被刀且有解药，必须立即自救才能存活
3. 毒药只能对存活的玩家使用，请查看上面的【存活玩家】列表
4. 解药只能救被狼人杀死的玩家
5. 根据游戏局势合理使用你的技能`)

		// UserMessage包含被刀信息和技能状态
		userMsg = fmt.Sprintf(`%s

`, recentEvents)

		// 告诉女巫今晚被刀的玩家信息
		if killedPlayerID > 0 {
			userMsg += fmt.Sprintf("⚠️ 今晚玩家%d被狼人杀死了。", killedPlayerID)

			// 特别强调：如果女巫自己被刀了
			if killedPlayerID == playerID {
				userMsg += fmt.Sprintf("\n\n🚨 警告：你自己（玩家%d）被狼人杀死了！", playerID)
			}
		} else {
			userMsg += "今晚没有人被狼人杀死。"
		}

		if canUseAntidote {
			userMsg += "\n你还有解药可以使用（救人）。"
			if killedPlayerID > 0 {
				userMsg += fmt.Sprintf("你可以选择救玩家%d。", killedPlayerID)
				if killedPlayerID == playerID {
					userMsg += fmt.Sprintf("\n💊 强烈建议：你应该使用解药自救（save:%d）以保证存活！", playerID)
				}
			}
		} else {
			userMsg += "\n你已经使用过解药了。"
		}

		if canUsePoison {
			userMsg += "\n你还有毒药可以使用（杀人）。"
			userMsg += "\n💀 毒药只能使用在存活玩家身上，请从上面的【存活玩家】列表中选择目标。"
		} else {
			userMsg += "\n你已经使用过毒药了。"
		}

		userMsg += `

请选择你的行动：
- 如果要救人，返回：save:玩家ID （只能救被狼人杀的玩家）
- 如果要毒人，返回：poison:玩家ID （只能毒存活的玩家）
- 如果不使用能力，返回：skip

例如：save:3 或 poison:5 或 skip`

	default:
		userMsg = recentEvents
	}

	return PromptMessages{
		SystemMessage: sysMsg.String(),
		UserMessage:   userMsg,
	}
}

// GetDaySpeechPrompt 获取白天发言提示词
func GetDaySpeechPrompt(systemPrompt, role, staticInfo, recentEvents string) PromptMessages {
	var sysMsg strings.Builder
	sysMsg.WriteString(systemPrompt)
	sysMsg.WriteString("\n\n")
	sysMsg.WriteString(staticInfo)
	sysMsg.WriteString(fmt.Sprintf(`

现在是白天发言阶段，你的角色是%s。
请根据游戏状态进行发言，内容应该包括：
1. 对昨晚情况的分析
2. 你的身份信息（可以隐藏或暴露，根据策略）
3. 你的投票倾向和理由

请用50-150字进行发言。`, role))

	userMsg := fmt.Sprintf(`%s

请进行发言。`, recentEvents)

	return PromptMessages{
		SystemMessage: sysMsg.String(),
		UserMessage:   userMsg,
	}
}

// GetVotePrompt 获取投票提示词
func GetVotePrompt(systemPrompt, role, staticInfo, recentEvents string) PromptMessages {
	var sysMsg strings.Builder
	sysMsg.WriteString(systemPrompt)
	sysMsg.WriteString("\n\n")
	sysMsg.WriteString(staticInfo)
	sysMsg.WriteString(fmt.Sprintf(`

现在是投票阶段，你的角色是%s。
请根据最近事件中发生的事情，选择一名玩家投票出局。
投票时不能选择自己和已经出局的玩家。`, role))

	// 狼人特殊策略
	if role == "狼人" {
		sysMsg.WriteString(`

⚠️ 狼人投票策略：
1. 尽量避免投票给狼人队友（在上面的【存活玩家】中标记为[狼人队友]的玩家）
2. 除非队友已经暴露得太明显，必须投票给对方以保全自己
3. 优先投票给威胁最大的神职玩家或跳身份的玩家
4. 注意票型，避免让好人察觉你在保护队友`)
	}

	userMsg := fmt.Sprintf(`%s

请只返回目标玩家的ID（数字），不要有其他内容。
例如：3，如果想弃票则返回：0`, recentEvents)

	return PromptMessages{
		SystemMessage: sysMsg.String(),
		UserMessage:   userMsg,
	}
}

// GetHunterShootPrompt 获取猎人开枪提示词
func GetHunterShootPrompt(systemPrompt, staticInfo, recentEvents string) PromptMessages {
	var sysMsg strings.Builder
	sysMsg.WriteString(systemPrompt)
	sysMsg.WriteString("\n\n")
	sysMsg.WriteString(staticInfo)
	sysMsg.WriteString(`

你是猎人，你已经死亡。现在你可以开枪带走一名玩家。
请选择你要射杀的目标。`)

	userMsg := fmt.Sprintf(`%s

请只返回目标玩家的ID（数字），不要有其他内容。
例如：3`, recentEvents)

	return PromptMessages{
		SystemMessage: sysMsg.String(),
		UserMessage:   userMsg,
	}
}

// GetWitchAntidotePrompt 获取女巫解药提示词
func GetWitchAntidotePrompt(systemPrompt, staticInfo, recentEvents string, killedPlayerID, playerID int) PromptMessages {
	var sysMsg strings.Builder
	sysMsg.WriteString(systemPrompt)
	sysMsg.WriteString("\n\n")
	sysMsg.WriteString(staticInfo)
	sysMsg.WriteString(`

你是女巫。你有一瓶解药（救人）和一瓶毒药（杀人），每种只能使用一次。
现在是使用解药的时机。

重要提示：
1. 解药只能救被狼人杀死的玩家
2. 如果你自己被刀且有解药，强烈建议立即自救以保证存活
3. 解药使用后不能再使用`)

	userMsg := fmt.Sprintf(`%s

`, recentEvents)

	if killedPlayerID > 0 {
		userMsg += fmt.Sprintf("⚠️ 今晚玩家%d被狼人杀死了。\n", killedPlayerID)

		// 特别强调：如果女巫自己被刀了
		if killedPlayerID == playerID {
			userMsg += fmt.Sprintf("\n🚨 警告：你自己（玩家%d）被狼人杀死了！\n", playerID)
			userMsg += fmt.Sprintf("💊 强烈建议：你应该使用解药自救以保证存活！\n")
		}
	}

	userMsg += `
是否使用解药救人？
- 如果使用解药，返回：玩家ID， 例如：3 
- 如果不使用，返回：no 

例如：3 或 no`

	return PromptMessages{
		SystemMessage: sysMsg.String(),
		UserMessage:   userMsg,
	}
}

// GetWitchPoisonPrompt 获取女巫毒药提示词
func GetWitchPoisonPrompt(systemPrompt, staticInfo, recentEvents string, playerID int) PromptMessages {
	var sysMsg strings.Builder
	sysMsg.WriteString(systemPrompt)
	sysMsg.WriteString("\n\n")
	sysMsg.WriteString(staticInfo)
	sysMsg.WriteString(`

你是女巫。你有一瓶解药（救人）和一瓶毒药（杀人），每种只能使用一次。
现在可以选择是否使用毒药。

重要提示：
1. 毒药只能对存活的玩家使用，请查看上面的【存活玩家】列表
2. 毒药使用后不能再使用
3. 根据游戏局势合理使用你的技能`)

	userMsg := fmt.Sprintf(`%s

💀 是否使用毒药杀人？毒药只能使用在存活玩家身上，请从上面的【存活玩家】列表中选择目标。

请选择你的行动：
- 如果要毒人，返回：玩家ID， 例如：3 
- 如果不使用毒药，返回：no`, recentEvents)

	return PromptMessages{
		SystemMessage: sysMsg.String(),
		UserMessage:   userMsg,
	}
}
