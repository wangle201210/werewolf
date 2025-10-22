package main

import (
	"context"
	"log"
	"os"

	"github.com/cloudwego/eino-ext/components/model/qwen"
	"github.com/wangle201210/werewolf/internal/agent"
	"github.com/wangle201210/werewolf/internal/game"
)

func main() {
	// 从环境变量获取 OpenAI API Key
	apiKey := os.Getenv("SILICONFLOW_API_KEY")
	// if apiKey == "" {
	// 	log.Fatal("请设置 OPENAI_API_KEY 环境变量")
	// }

	// 获取模型名称，默认使用 gpt-3.5-turbo
	modelName := os.Getenv("OPENAI_MODEL")
	// if modelName == "" {
	// 	log.Fatal("请设置 OPENAI_MODEL 环境变量")
	// }

	baseURL := os.Getenv("OPENAI_API_BASE")
	// modelName = "deepseek-ai/DeepSeek-V3"
	modelName = "Pro/deepseek-ai/DeepSeek-V3"
	baseURL = "https://api.siliconflow.cn/v1"
	// 创建游戏配置
	// 标准6人局：2狼人 + 1预言家 + 1守卫 + 2村民
	config := map[game.RoleType]int{
		game.RoleWerewolf: 3,
		game.RoleSeer:     1,
		game.RoleWitch:    1,
		game.RoleHunter:   1,
		game.RoleVillager: 3,
	}

	// 初始化游戏引擎
	engine := game.NewEngine(config)

	// 获取游戏中实际存在的角色
	gameRoles := engine.GetGameRoles()

	// 生成系统提示词（只包含本局游戏中的角色）
	systemPrompt := agent.GetSystemPrompt(gameRoles)

	log.Println("=== 本局游戏角色配置 ===")
	for _, role := range gameRoles {
		log.Printf("- %s", role.String())
	}
	log.Println()

	// 创建控制器
	controller := game.NewController(engine)
	// thinking := false
	// 为每个玩家创建 AI 代理
	for _, player := range engine.State.Players {
		// 创建 LLM 客户端
		llm, err := qwen.NewChatModel(context.Background(), &qwen.ChatModelConfig{
			APIKey:  apiKey,
			Model:   modelName,
			BaseURL: baseURL,
			// EnableThinking: &thinking,
		})
		if err != nil {
			log.Fatalf("创建 LLM 客户端失败: %v", err)
		}

		// 创建 AI 代理（传入系统提示词）
		aiAgent := agent.NewAgent(llm, player, systemPrompt)

		// 注册代理
		controller.RegisterAgent(player.ID, aiAgent)
	}

	// 运行游戏
	ctx := context.Background()
	if err := controller.Run(ctx); err != nil {
		log.Fatalf("游戏运行失败: %v", err)
	}

	log.Println("游戏结束！")
}
