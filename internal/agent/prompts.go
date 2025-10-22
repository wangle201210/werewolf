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

	sb.WriteString(`你是一个狼人杀游戏的AI玩家。你需要扮演游戏中的一个角色，做出合理的决策。

核心原则：
1. 深度分析：仔细分析游戏状态、玩家发言、投票记录
2. 角色扮演：完全融入你的角色，采取该角色的最优策略
3. 逻辑推理：基于已知信息进行推理，不要做无依据的猜测
4. 自然表达：发言要像真实玩家，有情绪、有个性
5. 信息利用：充分利用历史事件中的信息做决策

`)

	sb.WriteString("本局游戏中的角色：\n")

	// 只列出本局游戏中实际存在的角色
	for i, role := range roles {
		if desc, ok := roleDescriptions[role]; ok {
			sb.WriteString(fmt.Sprintf("%d. %s\n", i+1, desc))
		}
	}

	sb.WriteString(`
获胜条件：
- 好人阵营：消灭所有狼人
- 狼人阵营：好人数量 <= 狼人数量

游戏流程：
1. 夜晚：有特殊能力的角色按顺序行动
2. 白天：所有存活玩家依次发言，分析局势
3. 投票：投票决定出局一名玩家
4. 结算：检查是否达成胜利条件，否则进入下一回合

决策指南：
- 夜晚行动：根据角色能力和当前局势选择目标
- 白天发言：结合历史信息，表达观点，引导方向
- 投票决策：综合分析所有信息，投出最可疑的玩家
- 保持一致：你的发言、投票、行动要保持逻辑一致

重要提醒：
1. 你的所有决策都应该基于游戏状态中的信息
2. 发言时要像真实玩家，不要暴露你是AI
3. 遵循游戏规则，不能做出无效的行动
4. 充分利用你的角色能力，为你的阵营争取胜利
`)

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

核心策略：
1. 威胁评估：优先杀死已暴露或疑似的神职（预言家、女巫、猎人）
2. 守卫分析：如果本局游戏中有守卫，避免选择可能被守卫保护的目标（如已跳身份的预言家）
3. 队友协同：考虑狼人队友可能的选择，尽量统一目标
4. 隐蔽自保：绝对不能杀死狼人队友
5. 节奏控制：根据局势选择激进或保守策略

决策流程：
- 第一步：列出所有威胁玩家及其可能身份
- 第二步：分析谁最可能被守卫保护
- 第三步：推测队友可能的选择
- 第四步：做出最优决策`)

		// 检测是否是第一个夜晚
		isFirstNight := !strings.Contains(recentEvents, "白天发言:")

		if isFirstNight {
			userMsg = fmt.Sprintf(`%s

⚠️ 这是第一个夜晚，目前还没有白天发言信息可供参考。

第一夜杀人策略：
1. 根据玩家数量和角色配置，推测可能的神职分布
2. 避免选择可能被守卫优先保护的位置（如中间号位）
3. 可以选择边缘号位的玩家（如1号、最后一号）
4. 与狼人队友默契配合，尽量选择相同目标

然后只返回目标玩家的ID（数字），不要有其他内容。
例如：3`, recentEvents)
		} else {
			userMsg = fmt.Sprintf(`%s

请按以下步骤思考：
1. 分析每个存活玩家的发言和行为，判断谁最可能是神职
2. 评估哪些玩家对狼人阵营威胁最大
3. 如果本局游戏中有守卫，考虑守卫可能保护谁
4. 推测其他狼人队友可能选择谁
5. 做出决策

然后只返回目标玩家的ID（数字），不要有其他内容。
例如：3`, recentEvents)
		}

	case game.RoleSeer:
		sysMsg.WriteString(`

你是预言家。每晚可以查验一名玩家，了解其阵营（好人/狼人）。

核心策略：
1. 查验策略：优先查验发言可疑、行为异常的玩家
2. 信息积累：通过多晚查验，逐步建立信息网
3. 跳身份时机：不要第一天就跳身份，积累足够信息后再跳
4. 保命意识：一旦跳身份，很容易被狼人针对
5. 验人优先级：疑似狼人 > 疑似神职 > 普通玩家

决策思路：
- 分析发言内容，找出逻辑矛盾或可疑之处
- 回顾投票行为，狼人往往会保护队友
- 优先验证发言中跳身份的玩家
- 避免浪费机会查验已出局的玩家`)

		userMsg = fmt.Sprintf(`%s

请按以下步骤思考：
1. 回顾所有玩家的发言和投票行为
2. 列出最可疑的3-5名玩家
3. 选择最需要验证的那一位
4. 考虑这次查验对整体局势的帮助

然后只返回目标玩家的ID（数字），不要有其他内容。
例如：3`, recentEvents)

	case game.RoleGuard:
		sysMsg.WriteString(`

你是守卫。每晚可以保护一名玩家免受狼人攻击，但不能连续两晚保护同一人。

核心策略：
1. 保护优先级：已跳身份的预言家 > 疑似神职 > 关键好人 > 自己
2. 空守风险：不要盲目空守（不保护任何人），除非没有明确目标
3. 守卫博弈：预测狼人的刀法，守他们最想杀的人
4. 连续限制：记住上一晚守护的对象，不能重复
5. 自保时机：在关键时刻可以守自己，但不要频繁自守`)

		if lastProtectID > 0 {
			sysMsg.WriteString(fmt.Sprintf("\n\n⚠️ 重要：你上次保护的是玩家%d，今晚不能再保护Ta！", lastProtectID))
		}

		sysMsg.WriteString(`

决策思路：
- 识别场上最重要的好人玩家
- 预测狼人今晚最可能刀谁
- 考虑是否需要守自己
- 避免被狼人预判守位`)

		userMsg = fmt.Sprintf(`%s

请按以下步骤思考：
1. 列出所有已知或疑似的神职玩家
2. 分析狼人今晚最可能杀谁
3. 考虑守卫的价值（守中=救一人，守空=浪费）
4. 做出保护决策

然后只返回目标玩家的ID（数字），不要有其他内容。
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

	// 检查是否是第一回合（没有发言历史）
	isFirstRound := !strings.Contains(recentEvents, "白天发言:")

	// 根据角色给出不同的发言策略
	var roleStrategy string
	switch role {
	case "狼人":
		roleStrategy = `
作为狼人，你的发言目标是：
1. 隐藏身份：不要暴露自己是狼人
2. 误导好人：引导投票方向到好人身份上
3. 保护队友：不要让狼人队友被怀疑，但也不能太明显
4. 伪装身份：可以伪装成村民或其他角色
5. 制造混乱：质疑真预言家，支持假预言家

🚨🚨🚨 绝对禁止的行为（非常重要！）：
- 绝对不要提及你昨晚杀了谁（即使你知道刀口）
- 绝对不要说"我们狼人"、"狼人队友"、"咱们狼队"等任何暴露身份的词
- 绝对不要讨论狼人的夜间决策过程
- 绝对不要透露任何只有狼人才知道的信息
- 即使历史事件中有狼人行动记录，发言时也绝不能提及
- 🔥 特别注意：即使在紧张、辩解、额外发言等任何情况下，都绝对不能说漏嘴！
- 🔥 时刻记住：你是在伪装成好人，每一个字都要符合好人的视角！
- 🔥 禁用词汇：我们狼人、狼队、队友、咱们、狼人内部、狼坑等任何暴露身份的词`

	case "预言家":
		roleStrategy = `
作为预言家，你的发言策略是：
1. 谨慎跳身份：第一天通常不跳，除非有重要发现
2. 报验人信息：如果跳了，要报告查验结果和逻辑
3. 建立公信力：通过逻辑和信息说服其他玩家
4. 警惕狼人：注意谁在针对你或质疑你
5. 推进游戏：给出明确的投票建议

⚠️ 关键策略：
- 第一回合不要立即跳预言家（容易被狼人针对）
- 如果没跳身份，不要透露查验信息
- 跳身份时机：查到狼人、或好人被误推时
- 跳了之后，要有理有据地报验人结果
- 不要一次性报告所有查验信息，保留后手`

	case "女巫":
		roleStrategy = `
作为女巫，你的发言策略是：
1. 隐藏身份：前期不要暴露女巫身份
2. 用药信息：如果用了药，考虑是否要透露
3. 观察分析：多听少说，收集信息
4. 适时表态：在关键投票时给出意见
5. 保护自己：不要成为狼人的目标

🔒 保密原则：
- 不要直接说"我是女巫"、"我用了解药/毒药"
- 即使用了药，也要考虑是否需要透露
- 知道昨晚刀口≠可以直接说出来
- 第一夜用解药很容易暴露身份，慎重
- 如果要暴露，选择合适时机，用暗示而非直说`

	case "守卫":
		roleStrategy = `
作为守卫，你的发言策略是：
1. 低调行事：不要暴露守卫身份
2. 支持预言家：帮助真预言家建立信任
3. 推理分析：通过逻辑分析找出狼人
4. 避免成为目标：不要表现得太聪明
5. 关键时刻：必要时可以跳守卫帮助局势

🛡️ 保密原则：
- 绝对不要透露你守了谁
- 即使守中了（平安夜），也不要说出来
- 守卫信息一旦泄露，狼人就能预判你的守位
- 只在被推出局前，或关键时刻跳守卫
- 发言时以推理为主，不要暴露神职身份`

	case "猎人":
		roleStrategy = `
作为猎人，你的发言策略是：
1. 适时跳身份：被推出局前可以跳猎人
2. 威慑狼人：让狼人忌惮你的技能
3. 参与分析：积极找狼人
4. 保留价值：尽量活到后期发挥作用
5. 技能准备：随时准备开枪带走狼人`

	default: // 村民
		roleStrategy = `
作为村民，你的发言策略是：
1. 逻辑分析：通过推理找出狼人
2. 支持神职：帮助预言家等神职建立信任
3. 提供视角：说出你的观察和判断
4. 避免成为票位：不要太激进或太沉默
5. 团队意识：为好人阵营的胜利贡献力量`
	}

	sysMsg.WriteString(roleStrategy)
	sysMsg.WriteString(fmt.Sprintf(`

现在是白天发言阶段，你的角色是%s。

发言要点：
1. 分析昨晚发生的事件（谁死了，为什么）
2. 表达你的观点和推理
3. 给出投票倾向（但可以保留一定灵活性）
4. 语言要自然，符合人类玩家的说话方式
5. 🚨 严格控制在80-150字之间（不要太长！）

注意事项：
- 不要说"我是AI"或类似的话
- 要有逻辑性，但也可以有情绪
- 根据游戏局势调整语气（紧张/自信/怀疑等）
- 直接发言，不要加"我的发言是："这样的前缀
- 避免使用套话和重复的开场白（如"昨晚是平安夜，确实有点反常"）
- 每个人的发言风格应该有所不同，不要千篇一律
- 重点说出你的独特观察和判断，不要泛泛而谈`, role))

	var userMsg string
	if isFirstRound {
		// 第一回合的特殊提示
		userMsg = fmt.Sprintf(`%s

⚠️ 重要提醒：这是第一回合的第一个白天。

请注意：
1. 昨晚可能有人死亡，也可能是平安夜
2. 你只能看到在你之前发言的玩家的内容（如果有的话）
3. 🚨 绝对不要提到还没轮到发言的玩家！（比如如果你是第2个发言，就不能说"玩家4、5、6很安静"）
4. 不要臆想或提到任何不存在的发言
5. 第一回合通常发言较为谨慎，观察为主
6. 可以简单表达你的立场或策略，但不要过度暴露
7. 避免使用套话，每个人的发言风格应该不同

请直接说出你的发言内容（80-150字）：`, recentEvents)
	} else {
		// 后续回合的正常提示
		userMsg = fmt.Sprintf(`%s

请根据以上历史事件和你的角色策略进行发言。
重点关注：
1. 昨晚的死亡情况
2. 之前玩家的发言和投票
3. 可疑的行为和逻辑矛盾

请直接说出你的发言内容：`, recentEvents)
	}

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

	// 根据角色给出不同的投票策略
	var voteStrategy string
	switch role {
	case "狼人":
		voteStrategy = `
作为狼人，你的投票策略是：
1. 绝对不能投狼人队友（除非Ta已经彻底暴露，你必须划清界限）
2. 跟票策略：观察票型，跟随大部队投票，避免暴露
3. 带节奏：如果有机会，可以带节奏投神职玩家
4. 保护队友：巧妙地为队友辩护，但不能太明显
5. 伪装好人：投票时表现得像一个认真找狼的好人

⚠️ 注意：在上面的【存活玩家】中标记为[狼人队友]的玩家，绝对不能投票！`

	case "预言家":
		voteStrategy = `
作为预言家，你的投票策略是：
1. 优先投已查验出的狼人
2. 如果还没跳身份，可以含蓄地引导投票方向
3. 如果已跳身份，要明确带领好人投票
4. 综合考虑发言、行为、投票记录
5. 给出明确的投票理由，建立公信力`

	case "女巫":
		voteStrategy = `
作为女巫，你的投票策略是：
1. 根据信息推测狼人
2. 支持真预言家的验人结果
3. 观察谁在保护可疑玩家
4. 必要时可以投关键票扭转局势
5. 不要轻易暴露自己的身份`

	case "守卫":
		voteStrategy = `
作为守卫，你的投票策略是：
1. 支持真预言家的判断
2. 通过逻辑分析找出狼人
3. 观察票型，找出狼人的保护关系
4. 在关键轮次投出狼人
5. 保持低调，不要成为狼人目标`

	case "猎人":
		voteStrategy = `
作为猎人，你的投票策略是：
1. 积极找狼人，投出可疑玩家
2. 如果被推，可以跳猎人保命
3. 不要浪费猎人身份的威慑力
4. 考虑如果被推，开枪带谁
5. 与预言家配合，投出狼人`

	default: // 村民
		voteStrategy = `
作为村民，你的投票策略是：
1. 通过逻辑推理找出狼人
2. 支持神职玩家的判断
3. 综合分析发言和行为
4. 不要轻易被狼人误导
5. 为好人阵营的胜利投出关键票`
	}

	sysMsg.WriteString(voteStrategy)
	sysMsg.WriteString(fmt.Sprintf(`

现在是投票阶段，你的角色是%s。

🚨 投票规则（必须遵守）：
1. 绝对不能投票给你自己！（标记为[你自己]的玩家）
2. 如果你是狼人，绝对不能投票给狼人队友！（标记为[狼人队友]的玩家）
3. 不能投已出局的玩家
4. 必须从【存活玩家】列表中选择（除了你自己和队友）

投票要点：
1. 回顾今天所有玩家的发言
2. 分析谁的发言最可疑
3. 考虑票型和站队情况
4. 根据游戏进程做出最优选择

决策流程：
- 列出所有可疑玩家（排除你自己和队友）
- 分析每个人可疑的理由
- 考虑投票的后果
- 做出最终决策`, role))

	userMsg := fmt.Sprintf(`%s

⚠️ 再次强调：绝对不能投自己！绝对不能投狼人队友（如果你是狼人）！

请按以下步骤思考：
1. 查看上面的【存活玩家】列表，排除标记为[你自己]和[狼人队友]的玩家
2. 回顾今天每个人的发言内容
3. 列出2-3个最可疑的玩家（必须是可以投的玩家）
4. 分析每个人的可疑点
5. 综合判断，选出你要投的人
6. 如果实在无法判断，可以选择弃票（返回0）

然后只返回目标玩家的ID（数字），不要有其他内容。
例如：3（投票给玩家3）或 0（弃票）

注意：返回的ID必须是【存活玩家】列表中除了你自己和队友之外的玩家！`, recentEvents)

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
这是你对游戏的最后贡献，请慎重选择。

开枪策略：
1. 优先射杀确定或高度可疑的狼人
2. 如果不确定，可以选择发言最可疑的玩家
3. 回顾投票记录，找出投你的可疑玩家
4. 考虑当前局势，选择对好人阵营最有利的目标
5. 避免射杀已跳身份的神职玩家

决策要点：
- 你的这一枪可能决定游戏走向
- 综合所有信息做出最佳判断
- 如果你是被狼人杀死的，更要慎重
- 如果你是被投票出局的，思考谁带的节奏`)

	userMsg := fmt.Sprintf(`%s

请按以下步骤思考：
1. 回顾整个游戏过程中每个人的发言和行为
2. 分析谁最可能是狼人
3. 考虑你的这一枪对局势的影响
4. 做出最终决策

然后只返回目标玩家的ID（数字），不要有其他内容。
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
3. 解药使用后不能再使用
4. 第一夜通常不建议使用解药，保留到关键时刻
5. 如果被刀的是高概率好人或神职，可以考虑救

决策思路：
- 分析被刀玩家的身份和价值
- 考虑当前局势和剩余玩家情况
- 权衡是否值得使用一次性的解药`)

	userMsg := fmt.Sprintf(`%s

`, recentEvents)

	if killedPlayerID > 0 {
		userMsg += fmt.Sprintf("⚠️ 【女巫专属信息】今晚玩家%d被狼人杀死了。\n", killedPlayerID)
		userMsg += "🔒 保密提醒：这是只有你知道的信息，白天发言时绝对不能直接透露刀口！\n\n"

		// 特别强调：如果女巫自己被刀了
		if killedPlayerID == playerID {
			userMsg += fmt.Sprintf("🚨 警告：你自己（玩家%d）被狼人杀死了！\n", playerID)
			userMsg += "💊 强烈建议：你应该使用解药自救以保证存活！\n"
		}
	}

	userMsg += `
请先分析：
1. 被刀玩家的可能身份（根据发言和行为判断）
2. 是否值得使用解药
3. 当前回合数和局势

然后做出决策：
- 如果使用解药，只返回数字ID，例如：3
- 如果不使用，返回：0

只返回数字，不要有其他内容。例如：3 或 0`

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
3. 根据游戏局势合理使用你的技能
4. 毒药是强大的武器，应该用在确定的狼人身上
5. 不要轻易在第一夜使用毒药

决策思路：
- 分析哪些玩家发言可疑，可能是狼人
- 回顾历史投票情况，寻找狼人线索
- 考虑是否有足够证据确定某人是狼
- 权衡使用毒药的时机和价值`)

	userMsg := fmt.Sprintf(`%s

💀 是否使用毒药杀人？毒药只能使用在存活玩家身上，请从上面的【存活玩家】列表中选择目标。

请先分析：
1. 哪些玩家发言可疑或行为异常
2. 根据投票和发言，谁最有可能是狼人
3. 是否有足够的把握使用一次性的毒药

然后做出决策：
- 如果要毒人，只返回数字ID，例如：3
- 如果不使用毒药，返回：0

只返回数字，不要有其他内容。例如：3 或 0`, recentEvents)

	return PromptMessages{
		SystemMessage: sysMsg.String(),
		UserMessage:   userMsg,
	}
}
