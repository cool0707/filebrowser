export interface Point {
  x: number;
  y: number;
}

export interface Size {
  width: number;
  height: number;
}

/** How a picture is shown: enlarged around its middle, then moved */
export interface ZoomState extends Point {
  scale: number;
}

export const MAX_ZOOM = 8;
export const DOUBLE_TAP_ZOOM = 2.5;
export const NO_ZOOM: ZoomState = { scale: 1, x: 0, y: 0 };

export function distance(a: Point, b: Point): number {
  return Math.hypot(a.x - b.x, a.y - b.y);
}

export function middle(a: Point, b: Point): Point {
  return { x: (a.x + b.x) / 2, y: (a.y + b.y) / 2 };
}

/** Keeps the edges of the picture from coming into the stage, and centers a side that fits */
export function keepInStage(state: ZoomState, picture: Size, stage: Size): ZoomState {
  const limit = (value: number, side: number, space: number) => {
    const max = Math.max(0, (side * state.scale - space) / 2);
    return Math.min(max, Math.max(-max, value));
  };
  return {
    scale: state.scale,
    x: limit(state.x, picture.width, stage.width),
    y: limit(state.y, picture.height, stage.height),
  };
}

/** Zooms so that what is under `at` stays there. Points are relative to the middle of the stage. */
export function zoomAt(state: ZoomState, scale: number, at: Point): ZoomState {
  const next = Math.min(MAX_ZOOM, Math.max(1, scale));
  const ratio = next / state.scale;
  return { scale: next, x: at.x - (at.x - state.x) * ratio, y: at.y - (at.y - state.y) * ratio };
}
