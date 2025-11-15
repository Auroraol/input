/**
 * 使用koffi库与Windows API交互以切换输入法状态
 * 通过 Windows API 直接与电脑输入法管理器 (IME) 交互，实现获取或设置输入法状态
 */

import * as vscode from 'vscode';
import { getExtensionConfig } from './configManager';

const koffi = require('koffi');
const user32 = koffi.load('user32.dll')
const imm32 = koffi.load('imm32.dll')

const GetForegroundWindow = user32.stdcall("GetForegroundWindow", "int32", [])
const SendMessageW = user32.stdcall("SendMessageW", 'int32', ['long', 'int32', 'int32', 'int32'])
const ImmGetDefaultIMEWnd = imm32.stdcall("ImmGetDefaultIMEWnd", "int32", ["int32"])

// 从新的配置管理器获取配置
const config = getExtensionConfig();
let cnLParam = config.chineseModeCode;
let enLParam = config.englishModeCode;
let getWParam = config.getParam;
let setWParam = config.setParam;

/**
 * 发送消息到输入法
 * 由于发送了WM_IME_CONTROL消息, 因此应当使用IMN系列命令
 * 支持不同的输入法参数配置，以兼容各种中文输入法
 * WM_IME_CONTROL (0x283) 是专门用于输入法控制的消息
 * @param wParam 获取输入法状态的索引值, 具体值可能因输入法而异
 * @param lParam 中英文状态码, 具体值可能因输入法而异
 * @returns 消息发送的结果
 */
export function sendMsgtoIM(wParam: any, lParam: any) {
  let hwnd = GetForegroundWindow();
  let defaultIMEWnd = ImmGetDefaultIMEWnd(hwnd);
  // WM_IME_CONTROL (0x283) 是专门用于输入法控制的消息
  return SendMessageW(defaultIMEWnd, 0x283, wParam, lParam);
}

/**
 * 切换输入法
 *
 * 根据当前输入法的状态，发送消息到输入法程序
 * 当前输入法状态为中文则使用中文参数，否则使用英文参数
 *
 * @param shouldUseChinese 是否应该使用中文输入法
 */
export function switchIM(shouldUseChinese: boolean) {
  // 更新配置
  const config = getExtensionConfig();
  cnLParam = config.chineseModeCode;
  enLParam = config.englishModeCode;
  getWParam = config.getParam;
  setWParam = config.setParam;
  
  // 调用发送消息函数，传递获取窗口参数函数和根据当前输入法状态选择的语言参数
  sendMsgtoIM(setWParam, shouldUseChinese ? cnLParam : enLParam);
}

/**
 * 从IMM获取当前输入法状态
 *
 * 发送IMN_GETCONVERSIONMODE消息到IME, 获取当前输入法状态
 * <ime_cmode.h>, <ime.h>
 * #define IME_CMODE_ALPHANUMERIC          0x0000
 * #define IME_CMODE_NATIVE                0x0001
 * #define IME_CMODE_CHINESE               IME_CMODE_NATIVE
 * #define IME_CMODE_HANGUL                IME_CMODE_NATIVE
 * #define IME_CMODE_JAPANESE              IME_CMODE_NATIVE
 * ...
 * #define IME_CMODE_SYMBOL                0x0400
 * 中文: 0x001或0x401 英文: 0
 *
 * @returns {number} 返回sendMsgtoIM函数的执行结果
 */
export function getIM(): number {
  return 0x401 & sendMsgtoIM(getWParam, 0);
}