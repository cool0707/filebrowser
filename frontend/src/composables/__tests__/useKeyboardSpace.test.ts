import { describe, expect, it } from "vitest";
import { keyboardSpace } from "@/composables/useKeyboardSpace.ts";

describe("keyboardSpace", () => {
  it("is empty without a keyboard, or when the page got smaller itself", () => {
    expect(keyboardSpace(800, { height: 800, offsetTop: 0, scale: 1 })).toEqual({ covered: 0, moved: 0 });
    expect(keyboardSpace(500, { height: 500.4, offsetTop: 0, scale: 1 })).toEqual({ covered: 0, moved: 0 });
  });

  it("knows what the keyboard covers and how far the page was moved", () => {
    expect(keyboardSpace(800, { height: 500, offsetTop: 120, scale: 1 })).toEqual({ covered: 300, moved: 120 });
  });

  it("does not take zooming in for a keyboard", () => {
    expect(keyboardSpace(800, { height: 400, offsetTop: 100, scale: 2 })).toEqual({ covered: 0, moved: 0 });
  });
});
