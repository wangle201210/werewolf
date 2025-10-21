# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

This is an AI-powered Werewolf game implementation in Go, using the Eino LLM framework for AI agents.

- **Module**: `github.com/wangle201210/werewolf`
- **Go Version**: 1.24.5
- **Key Framework**: [Eino](https://github.com/cloudwego/eino) - CloudWeGo's LLM application framework

## Development Commands

### Building
```bash
go build -o werewolf cmd/game/main.go
```

### Running
```bash
# Set environment variables first
export OPENAI_API_KEY="your-key"
export OPENAI_MODEL="gpt-3.5-turbo"

# Run the game
go run cmd/game/main.go
```

### Testing
```bash
# Run all tests
go test ./...

# Run tests with verbose output
go test -v ./...

# Run a specific test
go test -v -run TestName ./path/to/package

# Run tests with coverage
go test -cover ./...
```

### Linting
```bash
# Run gofmt to format code
gofmt -w .

# Check formatting without modifying files
gofmt -l .

# Run go vet for static analysis
go vet ./...
```

### Dependencies
```bash
# Add a new dependency
go get package-name

# Update dependencies
go get -u ./...

# Tidy up go.mod and go.sum
go mod tidy
```

## Architecture

### High-Level Design

The project follows a clean architecture pattern with three main layers:

1. **Game Core** (`internal/game/`) - Pure game logic without AI dependencies
2. **AI Agent** (`internal/agent/`) - LLM integration using Eino framework
3. **Application** (`cmd/game/`) - Entry point that wires everything together

### Key Components

#### Game Core (`internal/game/`)

- **types.go**: Fundamental game types (roles, camps, phases, actions, events)
- **player.go**: Player entity with role-specific capabilities
- **state.go**: Game state management, tracking all players, events, and current phase
- **engine.go**: Game rules enforcement and action processing
- **controller.go**: Game flow orchestration (night → day → voting cycles)

#### AI Agent (`internal/agent/`)

- **agent.go**: AI player implementation using Eino's ChatModel interface
  - Wraps LLM calls for different game actions (night actions, speaking, voting)
  - Implements the `game.AIAgent` interface
- **prompts.go**: Prompt templates for different game scenarios

### Game Flow

1. **Initialization**: Create engine with player count and role configuration
2. **Night Phase**: Each role performs their action in sequence (werewolf → seer → guard → witch)
3. **Night Resolution**: Process deaths, protection, and special abilities
4. **Day Phase**: Players speak and discuss (AI-generated speeches)
5. **Voting Phase**: Players vote to eliminate someone
6. **Win Check**: After each phase, check if good or evil camp has won
7. **Repeat**: Continue until game ends

### Role-Specific Logic

Each role has unique abilities defined in `types.go` and processed in `engine.go`:

- **Werewolf**: `ActionKill` - targets one player per night
- **Seer**: `ActionCheck` - reveals a player's camp
- **Guard**: `ActionProtect` - protects one player (can't repeat on same player)
- **Witch**: `ActionSave` / `ActionPoison` - one-time use items
- **Hunter**: `ActionShoot` - triggered on death
- **Villager**: No night action, participates in discussion/voting

### Integration with Eino

The project uses Eino's `model.ChatModel` interface to interact with LLMs:

```go
// Create LLM instance
llm, err := openai.NewChatModel(ctx, &openai.ChatModelConfig{
    APIKey: apiKey,
    Model:  modelName,
})

// Create AI agent for each player
agent := agent.NewAgent(llm, player)
```

Each AI agent makes independent decisions based on:
- Their assigned role
- Current game state (visible to them)
- Prompt templates in `prompts.go`

### Configuration

Default game setup is in `cmd/game/main.go`:
```go
config := map[game.RoleType]int{
    game.RoleWerewolf: 2,
    game.RoleSeer:     1,
    game.RoleGuard:    1,
    game.RoleVillager: 2,
}
```

Add more roles by including them in the config map (e.g., `game.RoleWitch: 1`, `game.RoleHunter: 1`).

## Important Notes

- The `controller.go` orchestrates the entire game loop without knowing about AI implementation details
- The `agent.go` translates LLM responses into game actions
- Game state is immutable during action processing - all validations happen in `engine.go`
- Player information is filtered in `state.GetPublicInfo()` - players only see what they should know
- All game events are logged to `state.History` for potential replay/analysis

## Adding New Features

### Adding a New Role
1. Add role constant to `types.go` (e.g., `RoleWolfKing`)
2. Define role's camp in `GetCamp()` method
3. Add action type to `ActionType` enum if needed
4. Implement action processing in `engine.ProcessNightAction()`
5. Add prompt template in `prompts.go`
6. Update `agent.DecideNightAction()` to handle new role

### Adding New Game Modes
1. Modify `NewEngine()` to accept game mode parameter
2. Update `CheckWinCondition()` for custom win conditions
3. Adjust phase flow in `controller.runRound()` if needed
