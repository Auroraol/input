package main

import (
	"fmt"
	"time"

	"inputtip/ime"
)

func main() {
	// 创建IME实例
	// 超时时间1000ms，默认英文状态

	// 讯飞输入法规则（根据实际测试结果）：
	// - 状态码为奇数时为中文状态（状态码 1，转换模式 1025）
	// - 状态码为偶数时为英文状态（状态码 0，转换模式 0）
	// 可以使用两种规则之一：
	//   方案1：状态码奇数规则
	//   方案2：转换模式1025规则（更精确）
	modeRules := []ime.ModeRule{
		{StatusModeRule: "oddNum", ConversionModeRule: "", Status: 1}, // 状态码为奇数时为中文
		// 或者使用：{StatusModeRule: "", ConversionModeRule: "1025", Status: 1}, // 转换模式为1025时为中文
	}

	// 如果使用其他输入法（如微信输入法、搜狗输入法等），可以使用通用模式（规则为空）
	// modeRules := []ime.ModeRule{}

	imeManager := ime.NewIME(1000, modeRules, 0)

	fmt.Println("=== 输入法控制演示 ===")

	// 获取详细状态信息（先获取，用于调试）
	modeInfo := imeManager.CheckInputMode(0)
	fmt.Printf("输入法详细信息 - 状态码: %d, 转换模式: %d\n", modeInfo.StatusMode, modeInfo.ConversionMode)

	// 分析状态码和转换模式
	fmt.Printf("状态码分析: %d 是%s数\n", modeInfo.StatusMode, func() string {
		if modeInfo.StatusMode&1 == 0 {
			return "偶"
		}
		return "奇"
	}())
	fmt.Printf("转换模式分析: %d 的最低位是 %d\n", modeInfo.ConversionMode, modeInfo.ConversionMode&1)

	// 获取当前输入法状态
	currentMode := imeManager.GetInputMode(0) // 0表示当前活动窗口
	statusText := "英文"
	if currentMode == 1 {
		statusText = "中文"
	}
	fmt.Printf("当前输入法状态: %s (%d)\n", statusText, currentMode)
	fmt.Printf("使用的规则: StatusModeRule=\"evenNum\", ConversionModeRule=\"\", Status=1\n")
	fmt.Printf("规则匹配: 状态码%d是%s数，%s匹配规则\n",
		modeInfo.StatusMode,
		func() string {
			if modeInfo.StatusMode&1 == 0 {
				return "偶"
			}
			return "奇"
		}(),
		func() string {
			if modeInfo.StatusMode&1 == 0 {
				return "可以"
			}
			return "不能"
		}())
	fmt.Printf("默认状态 (baseStatus): %d (%s)\n", 0, "英文")
	fmt.Println("\n提示: 请切换到英文状态，然后再次运行程序，查看状态码是否变成奇数")

	// 如果是讯飞输入法，需要使用规则来判断
	// 讯飞输入法：状态码为偶数时为中文状态
	fmt.Println("\n--- 讯飞输入法规则测试 ---")
	feiyunRules := []ime.ModeRule{
		{StatusModeRule: "evenNum", ConversionModeRule: "", Status: 1}, // 状态码为偶数时为中文
	}
	imeManagerWithRule := ime.NewIME(1000, feiyunRules, 0) // 默认英文状态
	feiyunModeInfo := imeManagerWithRule.CheckInputMode(0)
	fmt.Printf("讯飞输入法详细信息 - 状态码: %d, 转换模式: %d\n", feiyunModeInfo.StatusMode, feiyunModeInfo.ConversionMode)
	feiyunMode := imeManagerWithRule.GetInputMode(0)
	feiyunStatusText := "英文"
	if feiyunMode == 1 {
		feiyunStatusText = "中文"
	}
	fmt.Printf("使用讯飞规则后的输入法状态: %s (%d)\n", feiyunStatusText, feiyunMode)
	fmt.Println("提示: 如果使用讯飞输入法，请在创建 IME 实例时添加规则")

	// 演示自定义规则模式
	fmt.Println("\n--- 自定义规则模式演示 ---")
	customRules := []ime.ModeRule{
		// 小狼毫(rime)输入法示例：转换模式为奇数时为中文
		{StatusModeRule: "", ConversionModeRule: "oddNum", Status: 1},
		// 讯飞输入法示例：状态码为偶数时为中文
		{StatusModeRule: "evenNum", ConversionModeRule: "", Status: 1},
		// 小鹤音形示例：转换模式为1025时为中文
		{StatusModeRule: "", ConversionModeRule: "1025", Status: 1},
	}

	customIme := ime.NewIME(1000, customRules, 0) // 默认英文状态
	fmt.Printf("自定义规则模式下的默认状态: %d\n", customIme.GetInputMode(0))

	// 切换输入法状态示例
	fmt.Println("\n--- 输入法切换演示 ---")
	fmt.Println("切换到中文状态...")
	customIme.SwitchToChinese(0)
	time.Sleep(500 * time.Millisecond) // 等待状态切换

	// 再次检查状态
	currentMode = customIme.GetInputMode(0)
	statusText = "英文"
	if currentMode == 1 {
		statusText = "中文"
	}
	fmt.Printf("切换后输入法状态: %s (%d)\n", statusText, currentMode)

	// 切换回英文状态
	fmt.Println("切换到英文状态...")
	customIme.SwitchToEnglish(0)
	time.Sleep(500 * time.Millisecond) // 等待状态切换

	// 最终状态检查
	currentMode = customIme.GetInputMode(0)
	statusText = "英文"
	if currentMode == 1 {
		statusText = "中文"
	}
	fmt.Printf("最终输入法状态: %s (%d)\n", statusText, currentMode)

	// 使用IsChinese方法检查状态
	fmt.Printf("当前是否为中文状态: %t\n", customIme.IsChinese(0))

	// 演示输入法切换方式
	fmt.Println("\n--- 输入法切换方式演示 ---")
	fmt.Println("设置切换方式为模拟 LShift...")
	customIme.SetSwitchStatus(ime.SwitchStatusLShift)
	fmt.Printf("当前切换方式: %d (0=DLL, 1=LShift, 2=RShift, 3=Ctrl+Space)\n", customIme.GetSwitchStatus())

	// 演示窗口切换自动切换功能
	fmt.Println("\n--- 窗口切换自动切换演示 ---")
	monitor := ime.NewWindowSwitchMonitor(customIme)

	// 添加自动切换规则示例
	rules := []ime.AutoSwitchRule{
		// 进程级规则：当切换到 notepad.exe 时，自动切换到中文
		{
			ExeName:     "notepad.exe",
			IsGlobal:    true,
			TargetState: 1, // 中文
		},
		// 标题级规则：当切换到 cmd.exe 且标题匹配时，自动切换到英文
		{
			ExeName:     "cmd.exe",
			IsGlobal:    false,
			IsRegex:     false,
			Title:       "命令提示符",
			TargetState: 0, // 英文
		},
	}
	monitor.SetRules(rules)
	fmt.Printf("已设置 %d 条自动切换规则\n", len(monitor.GetRules()))
	fmt.Println("提示: 在实际应用中，需要在循环中调用 monitor.CheckAndSwitch() 来检测窗口切换")

	// 演示热键切换功能
	fmt.Println("\n--- 热键切换演示 ---")
	hotkeyHandler := ime.NewHotkeyHandler(customIme)
	// 设置热键（虚拟键码示例：VK_F1=0x70, VK_F2=0x71, VK_F3=0x72）
	hotkeyHandler.SetHotkeyCN(0x70)   // F1 切换到中文
	hotkeyHandler.SetHotkeyEN(0x71)   // F2 切换到英文
	hotkeyHandler.SetHotkeyCaps(0x72) // F3 切换到大写锁定
	fmt.Println("已设置热键: F1=中文, F2=英文, F3=大写锁定")
	fmt.Println("提示: 在实际应用中，需要在循环中调用 hotkeyHandler.CheckHotkeys() 来检测热键")
	
	fmt.Println("\n=== 演示完成 ===")
}
