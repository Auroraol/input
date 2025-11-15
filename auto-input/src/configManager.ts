/**
 * 配置管理器
 * 用于管理自动切换输入法扩展的配置
 */

import * as vscode from 'vscode';

export interface ExtensionConfig {
    cursorColor: string | undefined;
    chineseModeCode: number;
    englishModeCode: number;
    getParam: number;
    setParam: number;
    enableCursorColorHint: boolean;
}

/**
 * 获取扩展配置
 * 例如: 
 {
  "autoShiftInput.chineseModeCode": 1,
  "autoShiftInput.englishModeCode": 0,
  "autoShiftInput.getParam": 1,
  "autoShiftInput.setParam": 2,
  "autoShiftInput.cursorColor": "#00c4da",
  "autoShiftInput.enableCursorColorHint": true
  }
 * @returns 扩展配置对象
 */
export function getExtensionConfig(): ExtensionConfig {
    const config = vscode.workspace.getConfiguration('autoShiftInput');
    
    return {
        cursorColor: config.get('cursorColor') ?? undefined,
        chineseModeCode: config.get('chineseModeCode', 1),
        englishModeCode: config.get('englishModeCode', 0),
        getParam: config.get('getParam', 0x001),
        setParam: config.get('setParam', 0x002),
        enableCursorColorHint: config.get('enableCursorColorHint', true)
    };
}

/**
 * 监听配置变化
 * @param listener 配置变化监听器
 * @returns Disposable 对象
 */
export function onConfigurationChanged(listener: (config: ExtensionConfig) => void): vscode.Disposable {
    return vscode.workspace.onDidChangeConfiguration((e) => {
        if (e.affectsConfiguration('autoShiftInput')) {
            listener(getExtensionConfig());
        }
    });
}

/**
 * 更新配置值
 * @param section 配置节
 * @param value 配置值
 * @returns Thenable<boolean>
 */
export function updateConfiguration(section: string, value: any): Thenable<boolean> {
    const config = vscode.workspace.getConfiguration('autoShiftInput');
    return config.update(section, value, vscode.ConfigurationTarget.Global).then(() => true);
}