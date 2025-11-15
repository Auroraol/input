package ime

import (
	"strconv"
	"strings"
	"syscall"
	"unsafe"
)

var (
	imm32                    = syscall.NewLazyDLL("imm32.dll")
	user32                   = syscall.NewLazyDLL("user32.dll")
	immGetDefaultIMEWnd      = imm32.NewProc("ImmGetDefaultIMEWnd")
	sendMessageTimeoutW      = user32.NewProc("SendMessageTimeoutW")
	getWindowThreadProcessId = user32.NewProc("GetWindowThreadProcessId")
	getKeyboardLayout        = user32.NewProc("GetKeyboardLayout")
	getForegroundWindow      = user32.NewProc("GetForegroundWindow")
	keybdEvent               = user32.NewProc("keybd_event")
	getWindowTextW           = user32.NewProc("GetWindowTextW")
)

// SwitchStatus 输入法切换方式
type SwitchStatus int

const (
	SwitchStatusDLL SwitchStatus = iota // 内部调用 DLL (默认)
	SwitchStatusLShift                   // 模拟输入 LShift
	SwitchStatusRShift                   // 模拟输入 RShift
	SwitchStatusCtrlSpace                // 模拟输入 Ctrl+Space
)

// IME 输入法管理器
type IME struct {
	checkTimeout uint32
	modeRules    []ModeRule
	baseStatus   int32
	switchStatus SwitchStatus // 输入法切换方式
}

// ModeRule 输入法模式规则
type ModeRule struct {
	StatusModeRule     string // 状态码规则
	ConversionModeRule string // 转换模式规则
	Status             int32  // 匹配状态 (1:中文, 0:英文)
}

// InputMode 输入法模式信息
type InputMode struct {
	StatusMode     int32 // 状态码
	ConversionMode int32 // 转换模式
}

// NewIME 创建新的IME实例
func NewIME(checkTimeout uint32, modeRules []ModeRule, baseStatus int32) *IME {
	return &IME{
		checkTimeout: checkTimeout,
		modeRules:    modeRules,
		baseStatus:   baseStatus,
		switchStatus: SwitchStatusDLL, // 默认使用 DLL 方式
	}
}

// SetSwitchStatus 设置输入法切换方式
func (ime *IME) SetSwitchStatus(status SwitchStatus) {
	ime.switchStatus = status
}

// GetSwitchStatus 获取输入法切换方式
func (ime *IME) GetSwitchStatus() SwitchStatus {
	return ime.switchStatus
}

// GetInputMode 获取当前输入法输入模式
func (ime *IME) GetInputMode(hwnd uintptr) int32 {
	if hwnd == 0 {
		hwnd = ime.GetFocusedWindow()
	}

	// 如果是通用模式(规则为空)，直接通过API获取
	if len(ime.modeRules) == 0 {
		statusMode := ime.GetOpenStatus(hwnd)
		if statusMode == 0 {
			return 0 // 输入法关闭，英文状态
		}
		
		conversionMode := ime.GetConversionMode(hwnd)
		// 通用模式判断逻辑（适用于大多数常见输入法，如微信输入法、搜狗输入法、QQ输入法等）
		// 如果转换模式的最低位为1，则为中文状态
		if conversionMode&1 != 0 {
			return 1 // 中文状态
		}
		// 如果转换模式为0，可能是英文状态
		// 注意：对于讯飞输入法等特殊输入法，需要使用规则来判断
		return 0 // 英文状态
	}

	// 获取状态码和转换模式
	statusMode := ime.GetOpenStatus(hwnd)
	conversionMode := ime.GetConversionMode(hwnd)

	// 存储默认状态，如果都不匹配，就返回预先指定的默认状态
	status := ime.baseStatus

	// 遍历规则匹配
	matched := false
	for _, rule := range ime.modeRules {
		sm := rule.StatusModeRule
		cm := rule.ConversionModeRule
		s := rule.Status

		statusMatch := ime.matchRule(statusMode, sm)
		conversionMatch := ime.matchRule(conversionMode, cm)
		
		if statusMatch && conversionMatch {
			// 匹配成功
			status = s
			matched = true
			break
		}
	}

	// 如果没有匹配任何规则，返回默认状态
	if !matched {
		status = ime.baseStatus
	}

	return status
}

// matchRule 匹配规则
func (ime *IME) matchRule(value int32, ruleValue string) bool {
	// 规则为空，默认匹配成功
	if ruleValue == "" {
		return true
	}

	// 特殊规则匹配
	switch ruleValue {
	case "evenNum": // 如果值是偶数
		return value&1 == 0
	case "oddNum": // 如果值是奇数
		return value&1 == 1
	default:
		// 检查值是否在规则列表中 (例如 "1/3/5")
		rules := strings.Split(ruleValue, "/")
		for _, rule := range rules {
			if rule == "" {
				continue
			}
			// 尝试转换为整数进行比较
			if ruleValue, err := strconv.Atoi(rule); err == nil {
				if int32(ruleValue) == value {
					return true
				}
			}
		}
		return false
	}
}

// CheckInputMode 获取系统返回的状态码和切换码
func (ime *IME) CheckInputMode(hwnd uintptr) *InputMode {
	if hwnd == 0 {
		hwnd = ime.GetFocusedWindow()
	}
	
	return &InputMode{
		StatusMode:     ime.GetOpenStatus(hwnd),
		ConversionMode: ime.GetConversionMode(hwnd),
	}
}

// SetInputMode 切换到指定的输入法状态
func (ime *IME) SetInputMode(mode int32, hwnd uintptr) {
	if hwnd == 0 {
		hwnd = ime.GetFocusedWindow()
	}

	// 如果使用模拟按键方式，且当前状态已经是目标状态，则不切换
	if ime.switchStatus != SwitchStatusDLL {
		currentMode := ime.GetInputMode(hwnd)
		if currentMode == mode {
			return // 已经是目标状态，不需要切换
		}
	}

	// 根据切换方式选择不同的实现
	switch ime.switchStatus {
	case SwitchStatusLShift:
		ime.switchByKey(0xA0) // VK_LSHIFT
	case SwitchStatusRShift:
		ime.switchByKey(0xA1) // VK_RSHIFT
	case SwitchStatusCtrlSpace:
		ime.switchByCtrlSpace()
	default:
		// 使用 DLL 方式
		if mode != 0 {
			ime.SetOpenStatus(1, hwnd)
			layout := ime.GetKeyboardLayout(hwnd)
			
			// 根据键盘布局设置转换模式
			switch layout {
			case 0x08040804: // 简体中文
				ime.SetConversionMode(1025, hwnd)
			case 0x04110411: // 日文
				ime.SetConversionMode(9, hwnd)
			default:
				// 默认设置为中文模式
				ime.SetConversionMode(1, hwnd)
			}
		} else {
			ime.SetOpenStatus(0, hwnd)
		}
	}
}

// switchByKey 通过模拟按键切换输入法状态
func (ime *IME) switchByKey(vkCode uint8) {
	// 按下
	keybdEvent.Call(uintptr(vkCode), 0, 0, 0)
	// 释放
	keybdEvent.Call(uintptr(vkCode), 0, 2, 0) // KEYEVENTF_KEYUP = 2
}

// switchByCtrlSpace 通过模拟 Ctrl+Space 切换输入法状态
func (ime *IME) switchByCtrlSpace() {
	// VK_CONTROL = 0x11, VK_SPACE = 0x20
	// 按下 Ctrl
	keybdEvent.Call(0x11, 0, 0, 0)
	// 按下 Space
	keybdEvent.Call(0x20, 0, 0, 0)
	// 释放 Space
	keybdEvent.Call(0x20, 0, 2, 0)
	// 释放 Ctrl
	keybdEvent.Call(0x11, 0, 2, 0)
}

// ToggleInputMode 切换输入法模式
func (ime *IME) ToggleInputMode(hwnd uintptr) {
	if hwnd == 0 {
		hwnd = ime.GetFocusedWindow()
	}
	
	currentMode := ime.GetInputMode(hwnd)
	ime.SetInputMode(1-currentMode, hwnd)
}

// GetOpenStatus 获取输入法打开状态
func (ime *IME) GetOpenStatus(hwnd uintptr) int32 {
	defaultImeWnd, _, _ := immGetDefaultIMEWnd.Call(hwnd)
	
	var status int32
	ret, _, _ := sendMessageTimeoutW.Call(
		defaultImeWnd,
		0x283,        // message
		0x5,          // wParam (获取打开状态)
		0,            // lParam
		0,            // flags
		uintptr(ime.checkTimeout),
		uintptr(unsafe.Pointer(&status)),
	)
	
	if ret == 0 {
		return 0
	}
	return status
}

// SetOpenStatus 设置输入法打开状态
func (ime *IME) SetOpenStatus(status int32, hwnd uintptr) {
	defaultImeWnd, _, _ := immGetDefaultIMEWnd.Call(hwnd)
	
	sendMessageTimeoutW.Call(
		defaultImeWnd,
		0x283,    // message
		0x6,      // wParam (设置打开状态)
		uintptr(status), // lParam
		0,        // flags
		uintptr(ime.checkTimeout),
		0,
	)
}

// GetConversionMode 获取转换模式
func (ime *IME) GetConversionMode(hwnd uintptr) int32 {
	defaultImeWnd, _, _ := immGetDefaultIMEWnd.Call(hwnd)
	
	var mode int32
	ret, _, _ := sendMessageTimeoutW.Call(
		defaultImeWnd,
		0x283,   // message
		0x1,     // wParam (获取转换模式)
		0,       // lParam
		0,       // flags
		uintptr(ime.checkTimeout),
		uintptr(unsafe.Pointer(&mode)),
	)
	
	if ret == 0 {
		return 0
	}
	return mode
}

// SetConversionMode 设置转换模式
func (ime *IME) SetConversionMode(mode int32, hwnd uintptr) {
	defaultImeWnd, _, _ := immGetDefaultIMEWnd.Call(hwnd)
	
	sendMessageTimeoutW.Call(
		defaultImeWnd,
		0x283,   // message
		0x2,     // wParam (设置转换模式)
		uintptr(mode), // lParam
		0,       // flags
		uintptr(ime.checkTimeout),
		0,
	)
}

// GetKeyboardLayout 获取键盘布局
func (ime *IME) GetKeyboardLayout(hwnd uintptr) uintptr {
	var processId uint32
	threadId, _, _ := getWindowThreadProcessId.Call(hwnd, uintptr(unsafe.Pointer(&processId)))
	
	layout, _, _ := getKeyboardLayout.Call(threadId)
	return layout
}

// GetFocusedWindow 获取焦点窗口
func (ime *IME) GetFocusedWindow() uintptr {
	hwnd, _, _ := getForegroundWindow.Call()
	return hwnd
}

// IsChinese 判断当前是否为中文输入法状态
func (ime *IME) IsChinese(hwnd uintptr) bool {
	return ime.GetInputMode(hwnd) == 1
}

// SwitchToChinese 切换到中文输入法
func (ime *IME) SwitchToChinese(hwnd uintptr) {
	ime.SetInputMode(1, hwnd)
}

// SwitchToEnglish 切换到英文输入法
func (ime *IME) SwitchToEnglish(hwnd uintptr) {
	ime.SetInputMode(0, hwnd)
}