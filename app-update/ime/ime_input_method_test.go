package ime

import (
	"testing"
	"time"
)

/**
go:build integration
+build integration
*/
/**
# 运行所有输入法测试
go test -tags=integration -v ./ime -run "TestFeiyun|TestSogou"

# 运行讯飞输入法测试
go test -tags=integration -v ./ime -run TestFeiyunInputMethod

# 运行搜狗输入法测试
go test -tags=integration -v ./ime -run TestSogouInputMethod

# 运行综合测试
go test -tags=integration -v ./ime -run TestInputMethodSwitching
*/

// TestFeiyunInputMethod 测试讯飞输入法的中英文切换
// 根据实际测试，讯飞输入法的规则可能是：
// - 状态码为奇数时为中文状态（状态码 1，转换模式 1025）
// - 状态码为偶数时为英文状态（状态码 0，转换模式 0）
// 或者根据转换模式判断：转换模式为 1025 时为中文
func TestFeiyunInputMethod(t *testing.T) {
	// 方案1：使用状态码规则（状态码为奇数时为中文）
	feiyunRules1 := []ModeRule{
		{StatusModeRule: "oddNum", ConversionModeRule: "", Status: 1}, // 状态码为奇数时为中文
	}

	// 方案2：使用转换模式规则（转换模式为 1025 时为中文）
	feiyunRules2 := []ModeRule{
		{StatusModeRule: "", ConversionModeRule: "1025", Status: 1}, // 转换模式为 1025 时为中文
	}

	// 先测试方案1
	ime1 := NewIME(1000, feiyunRules1, 0)
	t.Log("=== 讯飞输入法测试（方案1：状态码奇数=中文）===")
	testInputMethodSwitching(t, ime1, "状态码奇数规则")

	// 再测试方案2
	ime2 := NewIME(1000, feiyunRules2, 0)
	t.Log("\n=== 讯飞输入法测试（方案2：转换模式1025=中文）===")
	testInputMethodSwitching(t, ime2, "转换模式1025规则")
}

// testInputMethodSwitching 通用的输入法切换测试函数
func testInputMethodSwitching(t *testing.T, ime *IME, ruleDesc string) {
	// 1. 获取初始状态
	initialMode := ime.GetInputMode(0)
	modeInfo := ime.CheckInputMode(0)
	t.Logf("初始状态 - 状态码: %d, 转换模式: %d, 识别状态: %d (%s) [规则: %s]",
		modeInfo.StatusMode, modeInfo.ConversionMode, initialMode, getStatusText(initialMode), ruleDesc)

	// 2. 切换到中文状态
	t.Log("\n--- 切换到中文状态 ---")
	ime.SwitchToChinese(0)
	time.Sleep(300 * time.Millisecond) // 等待切换完成

	chineseModeInfo := ime.CheckInputMode(0)
	chineseMode := ime.GetInputMode(0)
	t.Logf("中文状态 - 状态码: %d, 转换模式: %d, 识别状态: %d (%s)",
		chineseModeInfo.StatusMode, chineseModeInfo.ConversionMode, chineseMode, getStatusText(chineseMode))

	// 验证识别结果
	if chineseMode == 1 {
		t.Log("✓ 成功识别为中文状态")
	} else {
		t.Logf("⚠ 识别为英文状态，但预期是中文状态（状态码: %d, 转换模式: %d）",
			chineseModeInfo.StatusMode, chineseModeInfo.ConversionMode)
	}

	// 3. 切换到英文状态
	t.Log("\n--- 切换到英文状态 ---")
	ime.SwitchToEnglish(0)
	time.Sleep(300 * time.Millisecond) // 等待切换完成

	englishModeInfo := ime.CheckInputMode(0)
	englishMode := ime.GetInputMode(0)
	t.Logf("英文状态 - 状态码: %d, 转换模式: %d, 识别状态: %d (%s)",
		englishModeInfo.StatusMode, englishModeInfo.ConversionMode, englishMode, getStatusText(englishMode))

	// 验证识别结果
	if englishMode == 0 {
		t.Log("✓ 成功识别为英文状态")
	} else {
		t.Logf("⚠ 识别为中文状态，但预期是英文状态（状态码: %d, 转换模式: %d）",
			englishModeInfo.StatusMode, englishModeInfo.ConversionMode)
	}

	// 4. 再次切换回中文状态（验证循环切换）
	t.Log("\n--- 再次切换到中文状态 ---")
	ime.SwitchToChinese(0)
	time.Sleep(300 * time.Millisecond)

	finalModeInfo := ime.CheckInputMode(0)
	finalMode := ime.GetInputMode(0)
	t.Logf("最终状态 - 状态码: %d, 转换模式: %d, 识别状态: %d (%s)",
		finalModeInfo.StatusMode, finalModeInfo.ConversionMode, finalMode, getStatusText(finalMode))

	// 5. 恢复初始状态
	if initialMode == 1 {
		ime.SwitchToChinese(0)
	} else {
		ime.SwitchToEnglish(0)
	}
	time.Sleep(200 * time.Millisecond)

	t.Log("=== 测试完成 ===")
}

// TestSogouInputMethod 测试搜狗输入法的中英文切换
// 搜狗输入法使用通用模式（规则为空），转换模式的最低位为1时为中文
func TestSogouInputMethod(t *testing.T) {
	// 搜狗输入法使用通用模式（无规则）
	ime := NewIME(1000, nil, 0) // 默认英文状态

	t.Log("=== 搜狗输入法测试 ===")

	// 1. 获取初始状态
	initialMode := ime.GetInputMode(0)
	modeInfo := ime.CheckInputMode(0)
	t.Logf("初始状态 - 状态码: %d, 转换模式: %d, 识别状态: %d (%s)",
		modeInfo.StatusMode, modeInfo.ConversionMode, initialMode, getStatusText(initialMode))

	// 2. 切换到中文状态
	t.Log("\n--- 切换到中文状态 ---")
	ime.SwitchToChinese(0)
	time.Sleep(300 * time.Millisecond) // 等待切换完成

	chineseModeInfo := ime.CheckInputMode(0)
	chineseMode := ime.GetInputMode(0)
	t.Logf("中文状态 - 状态码: %d, 转换模式: %d, 识别状态: %d (%s)",
		chineseModeInfo.StatusMode, chineseModeInfo.ConversionMode, chineseMode, getStatusText(chineseMode))

	// 验证转换模式的最低位应该是1（通用模式中文状态）
	if chineseModeInfo.ConversionMode&1 == 1 {
		t.Logf("✓ 中文状态下转换模式最低位是1，符合通用模式规则")
	} else {
		t.Logf("⚠ 中文状态下转换模式最低位是0，可能不符合通用模式规则")
	}

	// 验证识别结果
	if chineseMode == 1 {
		t.Log("✓ 成功识别为中文状态")
	} else {
		t.Logf("⚠ 识别为英文状态，但预期是中文状态（转换模式: %d）", chineseModeInfo.ConversionMode)
	}

	// 3. 切换到英文状态
	t.Log("\n--- 切换到英文状态 ---")
	ime.SwitchToEnglish(0)
	time.Sleep(300 * time.Millisecond) // 等待切换完成

	englishModeInfo := ime.CheckInputMode(0)
	englishMode := ime.GetInputMode(0)
	t.Logf("英文状态 - 状态码: %d, 转换模式: %d, 识别状态: %d (%s)",
		englishModeInfo.StatusMode, englishModeInfo.ConversionMode, englishMode, getStatusText(englishMode))

	// 验证转换模式的最低位应该是0（通用模式英文状态）
	if englishModeInfo.ConversionMode&1 == 0 {
		t.Logf("✓ 英文状态下转换模式最低位是0，符合通用模式规则")
	} else {
		t.Logf("⚠ 英文状态下转换模式最低位是1，可能不符合通用模式规则")
	}

	// 验证识别结果
	if englishMode == 0 {
		t.Log("✓ 成功识别为英文状态")
	} else {
		t.Logf("⚠ 识别为中文状态，但预期是英文状态（转换模式: %d）", englishModeInfo.ConversionMode)
	}

	// 4. 再次切换回中文状态（验证循环切换）
	t.Log("\n--- 再次切换到中文状态 ---")
	ime.SwitchToChinese(0)
	time.Sleep(300 * time.Millisecond)

	finalModeInfo := ime.CheckInputMode(0)
	finalMode := ime.GetInputMode(0)
	t.Logf("最终状态 - 状态码: %d, 转换模式: %d, 识别状态: %d (%s)",
		finalModeInfo.StatusMode, finalModeInfo.ConversionMode, finalMode, getStatusText(finalMode))

	// 5. 恢复初始状态
	if initialMode == 1 {
		ime.SwitchToChinese(0)
	} else {
		ime.SwitchToEnglish(0)
	}
	time.Sleep(200 * time.Millisecond)

	t.Log("\n=== 搜狗输入法测试完成 ===")
}

// TestInputMethodSwitching 综合测试：测试两种输入法的切换功能
func TestInputMethodSwitching(t *testing.T) {
	t.Log("=== 综合输入法切换测试 ===")

	// 测试讯飞输入法
	t.Log("\n[1/2] 测试讯飞输入法...")
	TestFeiyunInputMethod(t)

	// 测试搜狗输入法
	t.Log("\n[2/2] 测试搜狗输入法...")
	TestSogouInputMethod(t)

	t.Log("\n=== 综合测试完成 ===")
}

// TestFeiyunInputMethodToggle 测试讯飞输入法的切换功能（使用 Toggle）
func TestFeiyunInputMethodToggle(t *testing.T) {
	// 根据测试结果，使用状态码奇数规则或转换模式1025规则
	feiyunRules := []ModeRule{
		{StatusModeRule: "oddNum", ConversionModeRule: "", Status: 1}, // 状态码为奇数时为中文
	}

	ime := NewIME(1000, feiyunRules, 0)

	t.Log("=== 讯飞输入法切换测试（Toggle模式）===")

	// 获取初始状态
	initialMode := ime.GetInputMode(0)
	t.Logf("初始状态: %d (%s)", initialMode, getStatusText(initialMode))

	// 切换状态
	t.Log("执行切换...")
	ime.ToggleInputMode(0)
	time.Sleep(300 * time.Millisecond)

	toggledMode := ime.GetInputMode(0)
	t.Logf("切换后状态: %d (%s)", toggledMode, getStatusText(toggledMode))

	// 再次切换
	t.Log("再次执行切换...")
	ime.ToggleInputMode(0)
	time.Sleep(300 * time.Millisecond)

	finalMode := ime.GetInputMode(0)
	t.Logf("最终状态: %d (%s)", finalMode, getStatusText(finalMode))

	// 恢复初始状态
	if initialMode == 1 {
		ime.SwitchToChinese(0)
	} else {
		ime.SwitchToEnglish(0)
	}
	time.Sleep(200 * time.Millisecond)

	t.Log("=== 切换测试完成 ===")
}

// TestSogouInputMethodToggle 测试搜狗输入法的切换功能（使用 Toggle）
func TestSogouInputMethodToggle(t *testing.T) {
	ime := NewIME(1000, nil, 0) // 通用模式

	t.Log("=== 搜狗输入法切换测试（Toggle模式）===")

	// 获取初始状态
	initialMode := ime.GetInputMode(0)
	t.Logf("初始状态: %d (%s)", initialMode, getStatusText(initialMode))

	// 切换状态
	t.Log("执行切换...")
	ime.ToggleInputMode(0)
	time.Sleep(300 * time.Millisecond)

	toggledMode := ime.GetInputMode(0)
	t.Logf("切换后状态: %d (%s)", toggledMode, getStatusText(toggledMode))

	// 再次切换
	t.Log("再次执行切换...")
	ime.ToggleInputMode(0)
	time.Sleep(300 * time.Millisecond)

	finalMode := ime.GetInputMode(0)
	t.Logf("最终状态: %d (%s)", finalMode, getStatusText(finalMode))

	// 恢复初始状态
	if initialMode == 1 {
		ime.SwitchToChinese(0)
	} else {
		ime.SwitchToEnglish(0)
	}
	time.Sleep(200 * time.Millisecond)

	t.Log("=== 切换测试完成 ===")
}

// getStatusText 获取状态文本
func getStatusText(mode int32) string {
	if mode == 1 {
		return "中文"
	}
	return "英文"
}
