import { describe, expect, it } from "vitest";
import { keepInStage, MAX_ZOOM, NO_ZOOM, zoomAt } from "@/utils/imageZoom.ts";

const stage = { width: 100, height: 200 };
const picture = { width: 100, height: 50 };

describe("zoomAt", () => {
  it("keeps the point under the fingers in place", () => {
    const at = { x: 30, y: -10 };
    const state = zoomAt({ scale: 2, x: 5, y: 7 }, 3, at);
    // The same spot of the picture before and after
    expect((at.x - state.x) / state.scale).toBeCloseTo((at.x - 5) / 2);
    expect((at.y - state.y) / state.scale).toBeCloseTo((at.y - 7) / 2);
  });

  it("stays between the whole picture and the largest zoom", () => {
    expect(zoomAt(NO_ZOOM, 0.2, { x: 9, y: 9 })).toEqual(NO_ZOOM);
    expect(zoomAt(NO_ZOOM, 100, { x: 0, y: 0 }).scale).toBe(MAX_ZOOM);
  });
});

describe("keepInStage", () => {
  it("stops at the edges and centers a side that fits", () => {
    expect(keepInStage({ scale: 2, x: 500, y: 40 }, picture, stage)).toEqual({ scale: 2, x: 50, y: 0 });
    expect(keepInStage({ scale: 8, x: -10, y: -500 }, picture, stage)).toEqual({ scale: 8, x: -10, y: -100 });
  });
});
