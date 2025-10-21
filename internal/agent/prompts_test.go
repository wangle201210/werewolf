package agent

import (
	"strings"
	"testing"

	"github.com/wangle201210/werewolf/internal/game"
)

func TestGetSystemPrompt(t *testing.T) {
	// 测试标准6人局配置
	roles := []game.RoleType{
		game.RoleWerewolf,
		game.RoleSeer,
		game.RoleGuard,
		game.RoleVillager,
	}

	prompt := GetSystemPrompt(roles)

	// 验证提示词包含所有角色
	if !strings.Contains(prompt, "狼人") {
		t.Error("Prompt should contain '狼人'")
	}
	if !strings.Contains(prompt, "预言家") {
		t.Error("Prompt should contain '预言家'")
	}
	if !strings.Contains(prompt, "守卫") {
		t.Error("Prompt should contain '守卫'")
	}
	if !strings.Contains(prompt, "村民") {
		t.Error("Prompt should contain '村民'")
	}

	// 验证不应包含不存在的角色
	if strings.Contains(prompt, "女巫") {
		t.Error("Prompt should not contain '女巫' as it's not in this game")
	}
	if strings.Contains(prompt, "猎人") {
		t.Error("Prompt should not contain '猎人' as it's not in this game")
	}

	// 验证包含获胜条件
	if !strings.Contains(prompt, "获胜条件") {
		t.Error("Prompt should contain win conditions")
	}
}

func TestGetSystemPromptWithAllRoles(t *testing.T) {
	// 测试包含所有角色的配置
	roles := []game.RoleType{
		game.RoleWerewolf,
		game.RoleSeer,
		game.RoleGuard,
		game.RoleWitch,
		game.RoleHunter,
		game.RoleVillager,
	}

	prompt := GetSystemPrompt(roles)

	// 验证所有角色都被包含
	expectedRoles := []string{"狼人", "预言家", "守卫", "女巫", "猎人", "村民"}
	for _, role := range expectedRoles {
		if !strings.Contains(prompt, role) {
			t.Errorf("Prompt should contain '%s'", role)
		}
	}
}

func TestGetSystemPromptMinimal(t *testing.T) {
	// 测试最小配置（只有狼人和村民）
	roles := []game.RoleType{
		game.RoleWerewolf,
		game.RoleVillager,
	}

	prompt := GetSystemPrompt(roles)

	if !strings.Contains(prompt, "狼人") {
		t.Error("Prompt should contain '狼人'")
	}
	if !strings.Contains(prompt, "村民") {
		t.Error("Prompt should contain '村民'")
	}

	// 不应包含其他角色
	if strings.Contains(prompt, "预言家") {
		t.Error("Prompt should not contain '预言家'")
	}
	if strings.Contains(prompt, "守卫") {
		t.Error("Prompt should not contain '守卫'")
	}
}
