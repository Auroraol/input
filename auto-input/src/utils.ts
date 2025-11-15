/**
 * 提供通用工具函数
 */
import {Position, Range, TextDocument, window} from 'vscode';

/**
 * 在vscode状态栏显示日志信息
 * @param message 要显示的信息
 */
export function statusbarLogger(message: string) {
  window.setStatusBarMessage(message);
}

/**
 * 显示信息提示框
 * @param message 要显示的信息
 * @param confirm 确认按钮文本
 * @param cancel 取消按钮文本
 */
export function showInfo(message: string, confirm = 'Continue', cancel = 'Exit') {
  return new Promise(function (resolve, reject) {
    window.showInformationMessage(message, confirm, cancel).then(result => {
      (result === confirm) ? resolve(confirm) : reject(cancel);
    });
  });
}

/**
 * 获取文档中指定范围的字符
 * @param doc 文档对象
 * @param position 当前位置
 * @param leftBound 左边界偏移量
 * @param rightBound 右边界偏移量
 * @returns 指定范围内的文本
 */
export function getCharinRange(doc: TextDocument, position: Position, leftBound: number, rightBound: number){
  let range = new Range(position.line, position.character - leftBound, position.line, position.character + rightBound);
  return doc.getText(range);
}