package game

import (
	"testing"
)

func TestNewEngine(t *testing.T) {
	config := map[RoleType]int{
		RoleWerewolf: 2,
		RoleSeer:     1,
		RoleVillager: 3,
	}

	engine := NewEngine(config)

	if engine == nil {
		t.Fatal("Engine should not be nil")
	}

	if len(engine.State.Players) != 6 {
		t.Errorf("Expected 6 players, got %d", len(engine.State.Players))
	}

	// 验证角色分配
	roleCount := make(map[RoleType]int)
	for _, player := range engine.State.Players {
		roleCount[player.Role]++
	}

	if roleCount[RoleWerewolf] != 2 {
		t.Errorf("Expected 2 werewolves, got %d", roleCount[RoleWerewolf])
	}

	if roleCount[RoleSeer] != 1 {
		t.Errorf("Expected 1 seer, got %d", roleCount[RoleSeer])
	}

	if roleCount[RoleVillager] != 3 {
		t.Errorf("Expected 3 villagers, got %d", roleCount[RoleVillager])
	}
}

func TestCheckWinCondition(t *testing.T) {
	// 创建游戏
	config := map[RoleType]int{
		RoleWerewolf: 2,
		RoleVillager: 3,
	}
	engine := NewEngine(config)

	// 初始状态，游戏不应该结束
	isOver, _ := engine.State.CheckWinCondition()
	if isOver {
		t.Error("Game should not be over at start")
	}

	// 杀死所有狼人，好人应该获胜
	for _, player := range engine.State.Players {
		if player.Role == RoleWerewolf {
			player.Kill()
		}
	}

	isOver, winner := engine.State.CheckWinCondition()
	if !isOver {
		t.Error("Game should be over when all werewolves are dead")
	}
	if winner != CampGood {
		t.Errorf("Good camp should win, got %s", winner)
	}
}

func TestProcessNightAction(t *testing.T) {
	config := map[RoleType]int{
		RoleWerewolf: 1,
		RoleVillager: 1,
	}
	engine := NewEngine(config)

	// 找到狼人玩家
	var werewolf *Player
	var villager *Player
	for _, p := range engine.State.Players {
		if p.Role == RoleWerewolf {
			werewolf = p
		} else {
			villager = p
		}
	}

	// 狼人杀人
	action := Action{
		PlayerID: werewolf.ID,
		Type:     ActionKill,
		TargetID: villager.ID,
	}

	err := engine.ProcessNightAction(action)
	if err != nil {
		t.Errorf("Failed to process werewolf kill action: %v", err)
	}

	if engine.State.KilledPlayerID != villager.ID {
		t.Errorf("Expected killed player ID %d, got %d", villager.ID, engine.State.KilledPlayerID)
	}
}

func TestRoleGetCamp(t *testing.T) {
	tests := []struct {
		role     RoleType
		expected Camp
	}{
		{RoleWerewolf, CampEvil},
		{RoleVillager, CampGood},
		{RoleSeer, CampGood},
		{RoleGuard, CampGood},
		{RoleWitch, CampGood},
		{RoleHunter, CampGood},
	}

	for _, tt := range tests {
		if got := tt.role.GetCamp(); got != tt.expected {
			t.Errorf("Role %s: expected camp %s, got %s", tt.role, tt.expected, got)
		}
	}
}
