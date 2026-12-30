/**
 * Puts text at the cursor in a way the undo of the browser knows about. When that is not
 * possible it changes the field without an input event and returns false.
 */
export function insertAtCursor(el: HTMLTextAreaElement, value: string): boolean {
  el.focus();
  if (document.execCommand("insertText", false, value)) return true;
  el.setRangeText(value, el.selectionStart, el.selectionEnd, "end");
  return false;
}
