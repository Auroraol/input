# 输入法控制模块使用文档

## 目录

- [简介](#简介)
- [功能特性](#功能特性)
- [快速开始](#快速开始)
- [API 文档](#api-文档)
- [输入法规则配置](#输入法规则配置)
- [使用示例](#使用示例)
- [测试](#测试)
- [常见问题](#常见问题)

## 简介

这是一个使用 Go 语言实现的 Windows 输入法控制模块，通过调用 Windows API 实现对输入法状态的检测和切换。该模块完全实现了 InputTip 项目的输入法兼容机制核心功能。

## 功能特性

1. **输入法状态检测** - 检测当前输入法是中文还是英文状态
2. **输入法状态切换** - 切换输入法到指定状态（中文/英文）
3. **自定义规则支持** - 支持针对不同输入法配置不同的识别规则
4. **兼容多种输入法** - 通过规则配置可兼容各种中文输入法
5. **多种切换方式** - 支持 DLL API、模拟按键（LShift/RShift/Ctrl+Space）等多种切换方式
6. **窗口切换自动切换** - 支持根据窗口切换自动切换输入法状态（进程级/标题级匹配）
7. **热键切换** - 支持设置快捷键来快速切换输入法状态

## 快速开始

### 安装

```bash
cd src/utils/app-update
go mod tidy
```

### 基本使用

```go
package main

import (
    "fmt"
    "inputtip/ime"
)

func main() {
    // 创建 IME 实例（通用模式，适用于大多数输入法）
    imeManager := ime.NewIME(1000, nil, 0)
    
    // 获取当前输入法状态
    currentMode := imeManager.GetInputMode(0) // 0 表示当前活动窗口
    if currentMode == 1 {
        fmt.Println("当前是中文状态")
    } else {
        fmt.Println("当前是英文状态")
    }
    
    // 切换到中文
    imeManager.SwitchToChinese(0)
    
    // 切换到英文
    imeManager.SwitchToEnglish(0)
}
```

## API 文档

### IME 结构体

```go
type IME struct {
    checkTimeout uint32     // 超时时间（毫秒）
    modeRules    []ModeRule // 模式规则列表
    baseStatus   int32      // 默认状态（0=英文，1=中文）
    switchStatus SwitchStatus // 输入法切换方式
}
```

### 创建 IME 实例

```go
func NewIME(checkTimeout uint32, modeRules []ModeRule, baseStatus int32) *IME
```

**参数：**
- `checkTimeout`: 超时时间（毫秒），建议 1000
- `modeRules`: 输入法规则列表，nil 表示使用通用模式
- `baseStatus`: 默认状态，0=英文，1=中文

**示例：**
```go
// 通用模式（适用于大多数输入法）
ime := ime.NewIME(1000, nil, 0)

// 自定义规则模式
rules := []ime.ModeRule{
    {StatusModeRule: "oddNum", ConversionModeRule: "", Status: 1},
}
ime := ime.NewIME(1000, rules, 0)
```

### 核心方法

#### 状态检测

```go
// 获取当前输入法状态
func (ime *IME) GetInputMode(hwnd uintptr) int32
// 返回：1=中文，0=英文

// 获取详细的状态码和转换模式
func (ime *IME) CheckInputMode(hwnd uintptr) *InputMode
// 返回：包含 StatusMode 和 ConversionMode 的结构体

// 判断是否为中文状态
func (ime *IME) IsChinese(hwnd uintptr) bool
```

#### 状态切换

```go
// 设置输入法状态
func (ime *IME) SetInputMode(mode int32, hwnd uintptr)
// mode: 1=中文，0=英文

// 切换到中文状态
func (ime *IME) SwitchToChinese(hwnd uintptr)

// 切换到英文状态
func (ime *IME) SwitchToEnglish(hwnd uintptr)

// 切换输入法状态（切换）
func (ime *IME) ToggleInputMode(hwnd uintptr)
```

#### 切换方式配置

```go
// 设置输入法切换方式
func (ime *IME) SetSwitchStatus(status SwitchStatus)

// 获取输入法切换方式
func (ime *IME) GetSwitchStatus() SwitchStatus
```

**切换方式常量：**
```go
const (
    SwitchStatusDLL SwitchStatus = iota // 内部调用 DLL (默认)
    SwitchStatusLShift                   // 模拟输入 LShift
    SwitchStatusRShift                   // 模拟输入 RShift
    SwitchStatusCtrlSpace                // 模拟输入 Ctrl+Space
)
```

### 窗口切换自动切换

```go
// 创建窗口切换监听器
monitor := ime.NewWindowSwitchMonitor(ime)

// 添加自动切换规则
rule := ime.AutoSwitchRule{
    ExeName:     "notepad.exe",
    IsGlobal:    true,  // true=进程级，false=标题级
    IsRegex:     false, // true=正则匹配，false=相等匹配
    Title:       "",    // 窗口标题（仅标题级有效）
    TargetState: 1,     // 目标状态：1=中文，0=英文，2=大写锁定
}
monitor.AddRule(rule)

// 或者批量设置规则
rules := []ime.AutoSwitchRule{rule1, rule2}
monitor.SetRules(rules)

// 检查窗口切换并执行自动切换（需要在循环中调用）
monitor.CheckAndSwitch()
```

### 热键切换

```go
// 创建热键处理器
hotkeyHandler := ime.NewHotkeyHandler(ime)

// 设置热键（虚拟键码）
hotkeyHandler.SetHotkeyCN(0x70)   // F1 切换到中文
hotkeyHandler.SetHotkeyEN(0x71)   // F2 切换到英文
hotkeyHandler.SetHotkeyCaps(0x72) // F3 切换到大写锁定

// 检查热键并执行操作（需要在循环中调用）
hotkeyHandler.CheckHotkeys()
```

## 输入法规则配置

### ModeRule 结构体

```go
type ModeRule struct {
    StatusModeRule     string // 状态码规则
    ConversionModeRule string // 转换模式规则
    Status             int32  // 匹配状态 (1:中文, 0:英文)
}
```

### 预定义规则

- `evenNum` - 值为偶数
- `oddNum` - 值为奇数
- 数字列表 - 如 `"1/3/5"` 表示值为 1、3 或 5 时匹配

### 常见输入法配置

#### 1. 讯飞输入法

根据实际测试，讯飞输入法有两种配置方式：

**方案1：状态码奇数规则**
```go
rules := []ime.ModeRule{
    {StatusModeRule: "oddNum", ConversionModeRule: "", Status: 1}, // 状态码为奇数时为中文
}
```

**方案2：转换模式规则（更精确）**
```go
rules := []ime.ModeRule{
    {StatusModeRule: "", ConversionModeRule: "1025", Status: 1}, // 转换模式为1025时为中文
}
```

**状态码规律：**
- 中文状态：状态码 1（奇数），转换模式 1025
- 英文状态：状态码 0（偶数），转换模式 0

#### 2. 搜狗输入法

搜狗输入法使用通用模式（规则为空）：

```go
ime := ime.NewIME(1000, nil, 0) // 通用模式
```

**状态判断：**
- 转换模式最低位为 1 → 中文状态
- 转换模式最低位为 0 → 英文状态

#### 3. 小狼毫(rime)输入法

```go
rules := []ime.ModeRule{
    {StatusModeRule: "", ConversionModeRule: "oddNum", Status: 1}, // 转换模式为奇数时为中文
}
```

#### 4. 小鹤音形

```go
rules := []ime.ModeRule{
    {StatusModeRule: "", ConversionModeRule: "1025", Status: 1}, // 转换模式为1025时为中文
}
```

#### 5. 微信输入法、QQ输入法等

使用通用模式（规则为空）：

```go
ime := ime.NewIME(1000, nil, 0) // 通用模式
```

## 使用示例

### 示例1：基本使用（通用模式）

```go
package main

import (
    "fmt"
    "inputtip/ime"
)

func main() {
    // 创建 IME 实例（通用模式）
    imeManager := ime.NewIME(1000, nil, 0)
    
    // 获取当前状态
    mode := imeManager.GetInputMode(0)
    fmt.Printf("当前状态: %s\n", func() string {
        if mode == 1 {
            return "中文"
        }
        return "英文"
    }())
    
    // 切换到中文
    imeManager.SwitchToChinese(0)
    
    // 切换到英文
    imeManager.SwitchToEnglish(0)
}
```

### 示例2：讯飞输入法配置

```go
package main

import (
    "fmt"
    "inputtip/ime"
)

func main() {
    // 讯飞输入法规则
    rules := []ime.ModeRule{
        {StatusModeRule: "oddNum", ConversionModeRule: "", Status: 1},
    }
    
    imeManager := ime.NewIME(1000, rules, 0)
    
    // 获取详细状态信息
    modeInfo := imeManager.CheckInputMode(0)
    fmt.Printf("状态码: %d, 转换模式: %d\n", modeInfo.StatusMode, modeInfo.ConversionMode)
    
    // 获取当前状态
    mode := imeManager.GetInputMode(0)
    fmt.Printf("当前状态: %s\n", func() string {
        if mode == 1 {
            return "中文"
        }
        return "英文"
    }())
}
```

### 示例3：窗口切换自动切换

```go
package main

import (
    "time"
    "inputtip/ime"
)

func main() {
    imeManager := ime.NewIME(1000, nil, 0)
    
    // 创建窗口切换监听器
    monitor := ime.NewWindowSwitchMonitor(imeManager)
    
    // 配置自动切换规则
    rules := []ime.AutoSwitchRule{
        // 进程级规则：切换到 notepad.exe 时自动切换到中文
        {
            ExeName:     "notepad.exe",
            IsGlobal:    true,
            TargetState: 1,
        },
        // 标题级规则：切换到 cmd.exe 且标题为"命令提示符"时自动切换到英文
        {
            ExeName:     "cmd.exe",
            IsGlobal:    false,
            IsRegex:     false,
            Title:       "命令提示符",
            TargetState: 0,
        },
    }
    monitor.SetRules(rules)
    
    // 在循环中检测窗口切换
    for {
        monitor.CheckAndSwitch()
        time.Sleep(100 * time.Millisecond)
    }
}
```

### 示例4：热键切换

```go
package main

import (
    "time"
    "inputtip/ime"
)

func main() {
    imeManager := ime.NewIME(1000, nil, 0)
    
    // 创建热键处理器
    hotkeyHandler := ime.NewHotkeyHandler(imeManager)
    
    // 设置热键
    hotkeyHandler.SetHotkeyCN(0x70)   // F1 切换到中文
    hotkeyHandler.SetHotkeyEN(0x71)   // F2 切换到英文
    hotkeyHandler.SetHotkeyCaps(0x72) // F3 切换到大写锁定
    
    // 在循环中检测热键
    for {
        hotkeyHandler.CheckHotkeys()
        time.Sleep(50 * time.Millisecond)
    }
}
```

### 示例5：切换方式配置

```go
package main

import (
    "inputtip/ime"
)

func main() {
    imeManager := ime.NewIME(1000, nil, 0)
    
    // 设置切换方式为模拟 LShift
    imeManager.SetSwitchStatus(ime.SwitchStatusLShift)
    
    // 现在切换时会模拟按下 LShift 键
    imeManager.SwitchToChinese(0)
    imeManager.SwitchToEnglish(0)
    
    // 切换回 DLL 方式
    imeManager.SetSwitchStatus(ime.SwitchStatusDLL)
}
```

### 示例5：中英文切换

```go
package main

import (
    "fmt"
    "inputtip/ime"
)

func main() {
    imeManager := ime.NewIME(1000, nil, 0)
    
    // 方式1：传 0（推荐）
    mode1 := imeManager.GetInputMode(0)  // 自动获取当前活动窗口
    fmt.Printf("当前窗口状态: %d\n", mode1)
    
    // 方式2：先获取窗口句柄，再使用
    hwnd := imeManager.GetFocusedWindow()
    mode2 := imeManager.GetInputMode(hwnd)  // 使用获取到的句柄
    fmt.Printf("指定窗口状态: %d\n", mode2)
    
    // 方式3：切换操作（都传 0）
    imeManager.SwitchToChinese(0)  // 对当前活动窗口切换到中文
    imeManager.SwitchToEnglish(0)  // 对当前活动窗口切换到英文
    imeManager.ToggleInputMode(0)  // 对当前活动窗口切换状态
    
    // 方式4：切换操作（使用窗口句柄）
    hwnd = imeManager.GetFocusedWindow()
    imeManager.SwitchToChinese(hwnd)  // 对指定窗口切换到中文
}
```

## 测试

### 运行单元测试

```bash
go test ./ime
```

### 运行集成测试

集成测试需要真实的 Windows 环境和输入法支持：

```bash
# 运行所有输入法测试
go test -tags=integration -v ./ime -run "TestFeiyun|TestSogou"

# 运行讯飞输入法测试
go test -tags=integration -v ./ime -run TestFeiyunInputMethod

# 运行搜狗输入法测试
go test -tags=integration -v ./ime -run TestSogouInputMethod

# 运行综合测试
go test -tags=integration -v ./ime -run TestInputMethodSwitching
```

### 测试内容

- ✅ 讯飞输入法中英文切换测试
- ✅ 搜狗输入法中英文切换测试
- ✅ Toggle 切换功能测试
- ✅ 规则匹配测试

## 常见问题

### Q1: 如何确定输入法的规则？

A: 可以通过以下步骤确定：

1. 使用 `CheckInputMode()` 获取状态码和转换模式
2. 分别在中文和英文状态下记录这些值
3. 根据规律配置规则

示例代码：
```go
ime := ime.NewIME(1000, nil, 0)

// 切换到中文状态
ime.SwitchToChinese(0)
time.Sleep(300 * time.Millisecond)
chineseInfo := ime.CheckInputMode(0)
fmt.Printf("中文状态 - 状态码: %d, 转换模式: %d\n", 
    chineseInfo.StatusMode, chineseInfo.ConversionMode)

// 切换到英文状态
ime.SwitchToEnglish(0)
time.Sleep(300 * time.Millisecond)
englishInfo := ime.CheckInputMode(0)
fmt.Printf("英文状态 - 状态码: %d, 转换模式: %d\n", 
    englishInfo.StatusMode, englishInfo.ConversionMode)
```

### Q2: 为什么使用通用模式时识别不准确？

A: 通用模式适用于大多数常见输入法（如微信输入法、搜狗输入法、QQ输入法等），但对于特殊输入法（如讯飞输入法），需要使用自定义规则。

解决方案：根据实际测试结果配置相应的规则。

### Q3: 窗口切换自动切换不生效？

A: 检查以下几点：

1. 确保在循环中调用 `monitor.CheckAndSwitch()`
2. 检查规则配置是否正确（进程名、标题等）
3. 确保窗口切换时输入法可以正常切换状态

### Q4: 热键切换不生效？

A: 检查以下几点：

1. 确保在循环中调用 `hotkeyHandler.CheckHotkeys()`
2. 检查虚拟键码是否正确
3. 确保没有其他程序占用相同的热键

### Q5: 如何获取窗口句柄？

A: 使用 `GetFocusedWindow()` 方法：

```go
hwnd := ime.GetFocusedWindow()
mode := ime.GetInputMode(hwnd)
```

或者传入 0 表示当前活动窗口：

```go
mode := ime.GetInputMode(0) // 0 表示当前活动窗口
```

### Q6: 切换方式有什么区别？

A: 

- **DLL 方式（默认）**：直接调用 Windows API，最可靠，但某些输入法可能不支持
- **LShift/RShift**：模拟按下 Shift 键，适用于支持 Shift 切换的输入法
- **Ctrl+Space**：模拟按下 Ctrl+Space，通用性较好，但可能有快捷键冲突

建议：优先使用 DLL 方式，如果不行再尝试模拟按键方式。

## 注意事项

1. **仅支持 Windows 平台**（依赖 Windows API）
2. **需要管理员权限运行**以获得更好的兼容性
3. **不同输入法可能需要不同的规则配置**
4. **在某些安全软件环境下可能无法正常工作**
5. **窗口切换自动切换和热键切换需要在循环中调用检测方法**

## 相关链接

- [InputTip 项目](https://github.com/abgox/InputTip)

## 许可证

请参考项目根目录的 LICENSE 文件。

