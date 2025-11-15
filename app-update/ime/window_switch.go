package ime

import (
	"regexp"
	"syscall"
	"unsafe"
)

var (
	psapi                = syscall.NewLazyDLL("psapi.dll")
	getModuleFileNameExW = psapi.NewProc("GetModuleFileNameExW")
)

// AutoSwitchRule 自动切换规则
type AutoSwitchRule struct {
	ExeName   string // 进程名称
	IsGlobal  bool   // 是否进程级匹配（true=进程级，false=标题级）
	IsRegex   bool   // 是否正则匹配（仅标题级有效）
	Title     string // 窗口标题（仅标题级有效）
	TargetState int32 // 目标状态 (1:中文, 0:英文, 2:大写锁定)
}

// WindowSwitchMonitor 窗口切换监听器
type WindowSwitchMonitor struct {
	ime          *IME
	rules        []AutoSwitchRule
	lastWindow   string // 格式: "exe_name:title"
	lastExeName  string
}

// NewWindowSwitchMonitor 创建窗口切换监听器
func NewWindowSwitchMonitor(ime *IME) *WindowSwitchMonitor {
	return &WindowSwitchMonitor{
		ime:        ime,
		rules:      make([]AutoSwitchRule, 0),
		lastWindow: "",
		lastExeName: "",
	}
}

// AddRule 添加自动切换规则
func (wsm *WindowSwitchMonitor) AddRule(rule AutoSwitchRule) {
	wsm.rules = append(wsm.rules, rule)
}

// SetRules 设置自动切换规则列表
func (wsm *WindowSwitchMonitor) SetRules(rules []AutoSwitchRule) {
	wsm.rules = rules
}

// GetRules 获取自动切换规则列表
func (wsm *WindowSwitchMonitor) GetRules() []AutoSwitchRule {
	return wsm.rules
}

// CheckAndSwitch 检查窗口切换并执行自动切换
// 返回是否执行了切换操作
func (wsm *WindowSwitchMonitor) CheckAndSwitch() bool {
	hwnd := wsm.ime.GetFocusedWindow()
	if hwnd == 0 {
		return false
	}

	// 获取当前窗口信息
	exeName, _ := wsm.getWindowExeName(hwnd)
	title, _ := wsm.getWindowTitle(hwnd)
	
	currentWindow := exeName + ":" + title
	
	// 如果窗口没有变化，不执行切换
	if currentWindow == wsm.lastWindow {
		return false
	}

	// 检查是否需要切换
	targetState := wsm.matchRule(exeName, title)
	
	if targetState >= 0 {
		// 执行切换
		switch targetState {
		case 1: // 中文
			wsm.ime.SwitchToChinese(hwnd)
		case 0: // 英文
			wsm.ime.SwitchToEnglish(hwnd)
		case 2: // 大写锁定
			wsm.switchToCapsLock()
		}
		
		// 更新最后窗口信息
		wsm.lastWindow = currentWindow
		wsm.lastExeName = exeName
		return true
	}

	// 更新最后窗口信息（即使没有匹配到规则）
	wsm.lastWindow = currentWindow
	wsm.lastExeName = exeName
	return false
}

// matchRule 匹配规则，返回目标状态，-1表示不匹配
func (wsm *WindowSwitchMonitor) matchRule(exeName, title string) int32 {
	// 先检查进程级规则
	for _, rule := range wsm.rules {
		if rule.IsGlobal && rule.ExeName == exeName {
			// 进程级匹配：只有当从其他进程切换过来时才触发
			if wsm.lastExeName != "" && wsm.lastExeName != exeName {
				return rule.TargetState
			}
		}
	}

	// 再检查标题级规则
	for _, rule := range wsm.rules {
		if !rule.IsGlobal && rule.ExeName == exeName {
			// 标题级匹配：检查标题是否匹配
			var isMatch bool
			if rule.IsRegex {
				// 正则匹配
				matched, err := regexp.MatchString(rule.Title, title)
				if err == nil && matched {
					isMatch = true
				}
			} else {
				// 相等匹配
				isMatch = (rule.Title == title)
			}
			
			if isMatch {
				return rule.TargetState
			}
		}
	}

	return -1
}

// getWindowTitle 获取窗口标题
func (wsm *WindowSwitchMonitor) getWindowTitle(hwnd uintptr) (string, error) {
	buf := make([]uint16, 256)
	ret, _, _ := getWindowTextW.Call(
		hwnd,
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(len(buf)),
	)
	
	if ret == 0 {
		return "", syscall.GetLastError()
	}
	
	return syscall.UTF16ToString(buf), nil
}

// getWindowExeName 获取窗口进程名称
func (wsm *WindowSwitchMonitor) getWindowExeName(hwnd uintptr) (string, error) {
	var processId uint32
	_, _, _ = getWindowThreadProcessId.Call(hwnd, uintptr(unsafe.Pointer(&processId)))
	
	if processId == 0 {
		return "", syscall.GetLastError()
	}

	// 打开进程句柄
	hProcess, err := syscall.OpenProcess(0x0410, false, processId) // PROCESS_QUERY_INFORMATION | PROCESS_VM_READ
	if err != nil {
		return "", err
	}
	defer syscall.CloseHandle(hProcess)

	// 获取模块文件名
	buf := make([]uint16, 260)
	ret, _, _ := getModuleFileNameExW.Call(
		uintptr(hProcess),
		0,
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(len(buf)),
	)
	
	if ret == 0 {
		return "", syscall.GetLastError()
	}
	
	fullPath := syscall.UTF16ToString(buf)
	
	// 提取文件名（不含路径）
	exeName := fullPath
	for i := len(fullPath) - 1; i >= 0; i-- {
		if fullPath[i] == '\\' || fullPath[i] == '/' {
			exeName = fullPath[i+1:]
			break
		}
	}
	
	return exeName, nil
}

// Reset 重置监听器状态（用于窗口切换检测）
func (wsm *WindowSwitchMonitor) Reset() {
	wsm.lastWindow = ""
	wsm.lastExeName = ""
}

// switchToCapsLock 切换到大写锁定状态
func (wsm *WindowSwitchMonitor) switchToCapsLock() {
	// 获取当前 CapsLock 状态
	// VK_CAPITAL = 0x14
	// 这里需要检查当前状态，如果已经是大写锁定则不需要切换
	// 由于 Go 没有直接获取按键状态的 API，我们使用 keybd_event 来切换
	// 注意：这种方式可能会在某些情况下不准确
	keybdEvent.Call(0x14, 0, 0, 0) // 按下
	keybdEvent.Call(0x14, 0, 2, 0) // 释放
}

