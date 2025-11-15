package ime

var (
	getAsyncKeyState = user32.NewProc("GetAsyncKeyState")
)

// HotkeyHandler 热键处理器
type HotkeyHandler struct {
	ime           *IME
	hotkeyCN      uint32  // 切换到中文的热键虚拟键码
	hotkeyEN      uint32  // 切换到英文的热键虚拟键码
	hotkeyCaps    uint32  // 切换到大写锁定的热键虚拟键码
	lastKeyState  map[uint32]bool // 记录上次按键状态，用于检测按键按下事件
}

// NewHotkeyHandler 创建热键处理器
func NewHotkeyHandler(ime *IME) *HotkeyHandler {
	return &HotkeyHandler{
		ime:          ime,
		lastKeyState: make(map[uint32]bool),
	}
}

// SetHotkeyCN 设置切换到中文的热键（虚拟键码）
func (hh *HotkeyHandler) SetHotkeyCN(vkCode uint32) {
	hh.hotkeyCN = vkCode
}

// SetHotkeyEN 设置切换到英文的热键（虚拟键码）
func (hh *HotkeyHandler) SetHotkeyEN(vkCode uint32) {
	hh.hotkeyEN = vkCode
}

// SetHotkeyCaps 设置切换到大写锁定的热键（虚拟键码）
func (hh *HotkeyHandler) SetHotkeyCaps(vkCode uint32) {
	hh.hotkeyCaps = vkCode
}

// CheckHotkeys 检查热键是否被按下并执行相应操作
// 返回是否执行了操作
func (hh *HotkeyHandler) CheckHotkeys() bool {
	hwnd := hh.ime.GetFocusedWindow()
	if hwnd == 0 {
		return false
	}

	// 检查切换到中文的热键
	if hh.hotkeyCN != 0 && hh.isKeyPressed(hh.hotkeyCN) {
		hh.ime.SwitchToChinese(hwnd)
		return true
	}

	// 检查切换到英文的热键
	if hh.hotkeyEN != 0 && hh.isKeyPressed(hh.hotkeyEN) {
		hh.ime.SwitchToEnglish(hwnd)
		return true
	}

	// 检查切换到大写锁定的热键
	if hh.hotkeyCaps != 0 && hh.isKeyPressed(hh.hotkeyCaps) {
		hh.switchToCapsLock()
		return true
	}

	return false
}

// isKeyPressed 检查按键是否被按下（检测按下事件，不是持续状态）
func (hh *HotkeyHandler) isKeyPressed(vkCode uint32) bool {
	// 获取当前按键状态
	ret, _, _ := getAsyncKeyState.Call(uintptr(vkCode))
	currentState := (ret & 0x8000) != 0
	
	// 获取上次状态
	lastState, exists := hh.lastKeyState[vkCode]
	if !exists {
		lastState = false
	}
	
	// 更新状态
	hh.lastKeyState[vkCode] = currentState
	
	// 如果上次是未按下，现在是按下，则返回 true（检测到按下事件）
	if !lastState && currentState {
		return true
	}
	
	return false
}

// switchToCapsLock 切换到大写锁定状态
func (hh *HotkeyHandler) switchToCapsLock() {
	// VK_CAPITAL = 0x14
	keybdEvent.Call(0x14, 0, 0, 0) // 按下
	keybdEvent.Call(0x14, 0, 2, 0) // 释放
}

// Reset 重置热键处理器状态
func (hh *HotkeyHandler) Reset() {
	hh.lastKeyState = make(map[uint32]bool)
}

