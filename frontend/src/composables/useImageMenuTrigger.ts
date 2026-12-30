const LONG_PRESS_MS = 500;
const MOVE_TOLERANCE = 10;

/**
 * Opens a menu on a right click or long press. Safari on phones has no contextmenu event, so
 * touches are timed as well. `open` returns false where there is no menu.
 */
export function useImageMenuTrigger(open: (target: Element, x: number, y: number) => boolean) {
  let timer: ReturnType<typeof setTimeout> | undefined;
  let startX = 0;
  let startY = 0;

  function cancel() {
    clearTimeout(timer);
  }

  return {
    cancel,
    onContextMenu(event: MouseEvent) {
      cancel();
      if (open(event.target as Element, event.clientX, event.clientY)) event.preventDefault();
    },
    onTouchStart(event: TouchEvent) {
      cancel();
      const touch = event.touches[0];
      if (!touch || event.touches.length > 1) return;
      const target = event.target as Element;
      startX = touch.clientX;
      startY = touch.clientY;
      timer = setTimeout(() => open(target, startX, startY), LONG_PRESS_MS);
    },
    onTouchMove(event: TouchEvent) {
      const touch = event.touches[0];
      if (!touch || Math.hypot(touch.clientX - startX, touch.clientY - startY) > MOVE_TOLERANCE) cancel();
    },
  };
}
