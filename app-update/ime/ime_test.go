package ime

import (
	"testing"
)

// TestNewIME 测试创建新的IME实例
func TestNewIME(t *testing.T) {
	modeRules := []ModeRule{
		{StatusModeRule: "", ConversionModeRule: "oddNum", Status: 1},
	}

	ime := NewIME(1000, modeRules, 0)

	if ime.checkTimeout != 1000 {
		t.Errorf("Expected checkTimeout to be 1000, got %d", ime.checkTimeout)
	}

	if len(ime.modeRules) != 1 {
		t.Errorf("Expected modeRules length to be 1, got %d", len(ime.modeRules))
	}

	if ime.baseStatus != 0 {
		t.Errorf("Expected baseStatus to be 0, got %d", ime.baseStatus)
	}
}

// TestMatchRule 测试规则匹配功能
func TestMatchRule(t *testing.T) {
	ime := NewIME(1000, nil, 0)

	// 测试空规则
	if !ime.matchRule(1, "") {
		t.Error("Empty rule should match any value")
	}

	// 测试奇数规则
	if !ime.matchRule(1, "oddNum") {
		t.Error("1 should match oddNum rule")
	}

	if ime.matchRule(2, "oddNum") {
		t.Error("2 should not match oddNum rule")
	}

	// 测试偶数规则
	if !ime.matchRule(2, "evenNum") {
		t.Error("2 should match evenNum rule")
	}

	if ime.matchRule(1, "evenNum") {
		t.Error("1 should not match evenNum rule")
	}

	// 测试具体数值规则
	if !ime.matchRule(1025, "1025") {
		t.Error("1025 should match 1025 rule")
	}

	if ime.matchRule(1024, "1025") {
		t.Error("1024 should not match 1025 rule")
	}
}

// TestIsChinese 测试中文状态判断
func TestIsChinese(t *testing.T) {
	// 使用通用模式测试
	ime := NewIME(1000, nil, 0)

	// 由于我们无法在测试环境中真实获取输入法状态，
	// 这里只是测试方法是否能正常调用
	_ = ime.IsChinese(0)
}

// TestSwitchMethods 测试切换方法
func TestSwitchMethods(t *testing.T) {
	ime := NewIME(1000, nil, 0)

	// 测试方法是否能正常调用（不验证实际效果，因为需要真实窗口句柄）
	ime.SwitchToChinese(0)
	ime.SwitchToEnglish(0)
	ime.ToggleInputMode(0)
}

// TestGetInputModeWithRules 测试带规则的输入法状态获取
func TestGetInputModeWithRules(t *testing.T) {
	// 测试自定义规则模式
	rules := []ModeRule{
		{StatusModeRule: "", ConversionModeRule: "oddNum", Status: 1},
		{StatusModeRule: "evenNum", ConversionModeRule: "", Status: 1},
	}

	ime := NewIME(1000, rules, 0) // 默认英文状态

	// 测试通用模式（无规则）
	generalIme := NewIME(1000, nil, 1) // 默认中文状态

	// 验证对象创建成功
	if generalIme == nil {
		t.Error("Failed to create IME instance")
	}

	// 验证方法可以调用
	_ = ime.GetInputMode(0)
	_ = generalIme.GetInputMode(0)
}

// TestModeRuleStructure 测试ModeRule结构
func TestModeRuleStructure(t *testing.T) {
	rule := ModeRule{
		StatusModeRule:     "evenNum",
		ConversionModeRule: "oddNum",
		Status:             1,
	}

	if rule.StatusModeRule != "evenNum" {
		t.Errorf("Expected StatusModeRule to be 'evenNum', got '%s'", rule.StatusModeRule)
	}

	if rule.ConversionModeRule != "oddNum" {
		t.Errorf("Expected ConversionModeRule to be 'oddNum', got '%s'", rule.ConversionModeRule)
	}

	if rule.Status != 1 {
		t.Errorf("Expected Status to be 1, got %d", rule.Status)
	}
}

// TestInputModeStructure 测试InputMode结构
func TestInputModeStructure(t *testing.T) {
	mode := InputMode{
		StatusMode:     1,
		ConversionMode: 1025,
	}

	if mode.StatusMode != 1 {
		t.Errorf("Expected StatusMode to be 1, got %d", mode.StatusMode)
	}

	if mode.ConversionMode != 1025 {
		t.Errorf("Expected ConversionMode to be 1025, got %d", mode.ConversionMode)
	}
}

// TestCheckInputMode 测试输入法详细信息获取
func TestCheckInputMode(t *testing.T) {
	ime := NewIME(1000, nil, 0)

	// 验证方法可以调用
	mode := ime.CheckInputMode(0)

	// 验证返回对象不为nil
	if mode == nil {
		t.Error("CheckInputMode should return a non-nil InputMode")
	}
}
