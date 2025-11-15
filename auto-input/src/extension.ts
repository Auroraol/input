import * as vscode from 'vscode';
import { autoShift } from './autoShift';
import { getIM } from './switch-koffi';
import { getExtensionConfig } from './configManager';

/**
 * 插件的主入口点
 * 负责激活插件功能
 * @param context 扩展上下文
 */
export function activate(context: vscode.ExtensionContext) {
	console.log('auto-input 插件开始激活');
	
	// 添加状态栏项以显示插件状态
	const statusBarItem = vscode.window.createStatusBarItem(vscode.StatusBarAlignment.Right, 100);
	statusBarItem.text = "自动切换输入法已激活";
	statusBarItem.show();
	context.subscriptions.push(statusBarItem);
	
	// 注册获取输入法状态码的命令
	const getImCodeCommand = vscode.commands.registerCommand('shiftIm.getImCode', () => {
		const imCode = getIM();
		vscode.window.showInformationMessage(`当前输入法状态码: ${imCode}`);
		console.log(`当前输入法状态码: ${imCode}`);
		return imCode;
	});
	
	context.subscriptions.push(getImCodeCommand);
	
	// 调用 autoShift 函数
	autoShift(context);
	console.log('autoShift 初始化完成');
	
	// 显示插件已激活的通知
	vscode.window.showInformationMessage('Auto Shift Input 插件已激活!');
}

/**
 * 停用插件
 * 当插件被禁用时调用
 */
export function deactivate() {
	console.log('auto-input 插件停用');
}