# AI 狼人杀 (Werewolf Game)

基于 [Eino](https://github.com/cloudwego/eino) 框架实现的 AI 狼人杀游戏。

## 项目简介

这是一个使用 Go 语言和 Eino LLM 框架实现的 AI 狼人杀游戏。所有玩家都由 AI 控制，能够进行策略思考、发言、投票等完整的狼人杀游戏流程。

## 功能特性

- ✅ 完整的狼人杀游戏规则实现
- ✅ 支持多种角色：狼人、预言家、守卫、女巫、猎人、村民
- ✅ 基于 Eino 框架的 AI 代理系统
- ✅ 完整的游戏流程：夜晚行动 -> 白天讨论 -> 投票出局
- ✅ 详细的游戏日志输出

## 支持的角色

- **狼人 (Werewolf)**: 夜晚选择一名玩家杀死
- **预言家 (Seer)**: 夜晚查验一名玩家的身份
- **守卫 (Guard)**: 夜晚保护一名玩家（不能连续两晚保护同一人）
- **女巫 (Witch)**: 拥有一瓶解药和一瓶毒药，各只能使用一次
- **猎人 (Hunter)**: 死亡时可以开枪带走一名玩家
- **村民 (Villager)**: 参与白天讨论和投票

## 快速开始

### 前置要求

- Go 1.24.5 或更高版本
- OpenAI API Key（或兼容的 API）

### 安装依赖

```bash
go mod download
```

### 配置

创建 `.env` 文件并设置你的 OpenAI API Key：

```bash
export OPENAI_API_KEY="your-api-key-here"
export OPENAI_MODEL="gpt-3.5-turbo"  # 可选，默认使用 gpt-3.5-turbo
```

### 运行游戏

```bash
# 加载环境变量
source .env

# 运行游戏
go run cmd/game/main.go
```

或者直接构建并运行：

```bash
go build -o werewolf cmd/game/main.go
./werewolf
```

## 项目结构

```
werewolf/
├── cmd/
│   └── game/           # 主程序入口
│       └── main.go
├── internal/
│   ├── game/           # 游戏核心逻辑
│   │   ├── types.go    # 基础类型定义（角色、阵营、阶段等）
│   │   ├── player.go   # 玩家结构和方法
│   │   ├── state.go    # 游戏状态管理
│   │   ├── engine.go   # 游戏规则引擎
│   │   └── controller.go # 游戏流程控制
│   └── agent/          # AI 代理（使用 Eino）
│       ├── agent.go    # AI 代理实现
│       └── prompts.go  # 提示词模板
├── go.mod
├── go.sum
├── README.md
└── CLAUDE.md
```

## 游戏配置

默认配置为标准 6 人局：

- 2 名狼人
- 1 名预言家
- 1 名守卫
- 2 名村民

你可以在 `cmd/game/main.go` 中修改配置：

```go
config := map[game.RoleType]int{
    game.RoleWerewolf: 2,
    game.RoleSeer:     1,
    game.RoleGuard:    1,
    game.RoleWitch:    1,  // 添加女巫
    game.RoleHunter:   1,  // 添加猎人
    game.RoleVillager: 1,  // 调整村民数量
}
```

## 游戏规则

### 获胜条件

- **好人阵营获胜**：消灭所有狼人
- **狼人阵营获胜**：好人数量 ≤ 狼人数量

### 游戏流程

1. **夜晚阶段**
   - 狼人选择杀人目标
   - 预言家查验玩家身份
   - 守卫保护一名玩家
   - 女巫选择是否使用解药或毒药

2. **白天阶段**
   - 公布昨晚死亡信息
   - 所有存活玩家依次发言
   - 讨论并分析局势

3. **投票阶段**
   - 所有存活玩家投票
   - 得票最多的玩家出局
   - 猎人死亡时可以开枪

## 技术栈

- **语言**: Go 1.24.5
- **LLM 框架**: [Eino](https://github.com/cloudwego/eino) - CloudWeGo 开源的 LLM 应用开发框架
- **AI 模型**: OpenAI GPT 系列（可配置）

## 开发

### 构建

```bash
go build -o werewolf cmd/game/main.go
```

### 测试

```bash
go test ./...
```

### 代码格式化

```bash
go fmt ./...
```

## 参考项目

- [hikariming/AIWolfGame](https://github.com/hikariming/AIWolfGame) - AI 狼人杀游戏灵感来源
- [cloudwego/eino](https://github.com/cloudwego/eino) - Eino LLM 框架

## 许可证

MIT License

## 贡献

欢迎提交 Issue 和 Pull Request！

## 待实现功能

- [ ] 更多角色支持（白痴、狼王等）
- [ ] 游戏回放功能
- [ ] Web UI 界面
- [ ] 自定义提示词配置
- [ ] 多轮对话优化
- [ ] 游戏数据统计分析
