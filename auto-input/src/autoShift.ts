import * as vscode from 'vscode';
import { getScope } from './hscopes';
import { getIM, switchIM } from './switch-koffi';
import { statusbarLogger } from './utils';
import { getExtensionConfig } from './configManager';

// 从配置中获取光标颜色设置 
let config = getExtensionConfig();
let cursorColor = config.cursorColor;
let enableCursorColorHint = config.enableCursorColorHint;

let currentZh = false;
let previousZh = false;

/**
 * 实现自动切换输入法的核心逻辑
 * 自动切换函数，根据当前光标所在位置的代码结构自动调整视角
 *
 * @param context 扩展上下文，用于存储和访问扩展的状态和资源
 */
export function autoShift(context: vscode.ExtensionContext) {
  console.log('autoShift 函数被调用');
  let scopeText_cache = ""; // 初始化缓存

  // 监听配置变化
  context.subscriptions.push(
    vscode.workspace.onDidChangeConfiguration(e => {
      if (e.affectsConfiguration('autoShiftInput')) {
        config = getExtensionConfig();
        cursorColor = config.cursorColor;
        enableCursorColorHint = config.enableCursorColorHint;
      }
    })
  );

  // 处理光标位置变化
  const disposable = vscode.window.onDidChangeTextEditorSelection(async e => {
    // 获取语法作用域
    const hscopes = getScope(e.textEditor.document, e.selections[0].active);
    if (!hscopes) {
      console.log('Failed to get the scope, skipping...');
      return;
    }
    let scopeText = Array.isArray(hscopes) ? hscopes.join(';') : hscopes.toString();
    console.log('当前 scope:', scopeText);
    debugIMEStatus(scopeText);
    // 只有当作用域发生变化时才执行切换逻辑
    if (scopeText !== scopeText_cache) {
      scopeText_cache = scopeText;
      // 负责根据作用域决定是否切换输入法
      await toggleCondition(scopeText);
    }
  });
  
  context.subscriptions.push(disposable);
}

async function toggleCondition(scopeText: string) {
  console.log('toggleCondition 被调用，scopeText:', scopeText);

  const configuration = vscode.workspace.getConfiguration('workbench');
  let backConfig: any = configuration.get('colorCustomizations');
  // 判断是否应使用中文输入法：
  // 增加识别'math'的判断
  currentZh = shouldUseChineseInput(scopeText);
  console.log('currentZh:', currentZh);
  // 光标颜色提示
  if (enableCursorColorHint) {
    if (currentZh) {
      configuration.update('colorCustomizations', { ...backConfig, "editorCursor.foreground": cursorColor || undefined }, true);
    } else {
      configuration.update('colorCustomizations', { ...backConfig, "editorCursor.foreground": undefined }, true);
    }
  }
  // 状态未变，无需切换
  if (currentZh === previousZh) { 
    console.log('输入法状态未改变，无需切换');
    return;  
  } 
  // 切换输入法状态
  switchIM(currentZh);
  previousZh = currentZh || (getIM() >= 1);
}

/**
 * 判断是否应该使用中文输入法
 * @param scopeText 作用域文本
 * @returns boolean 是否应该使用中文输入法
 */
function shouldUseChineseInput(scopeText: string): boolean {
  return (scopeText.includes('comment') || scopeText.includes('text')) && !scopeText.includes('math');
}

/**
 * 分析光标周围的字符类型（中文/英文/空格）, 在vscode状态栏显示
 * @param scopeText 作用域文本
 */
function debugIMEStatus(scopeText: string) {
  let imeStatus = getIM();
  let shouldZh = shouldUseChineseInput(scopeText);
  statusbarLogger(`IM: ${imeStatus ? "zh" : "en"} / SC: ${shouldZh ? "zh" : "en"}`);
}