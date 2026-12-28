import type { VaporDirective } from "vue";

export const vFocus: VaporDirective<HTMLElement> = (el) => {
  // A longer timeout is sometimes needed to win a "focus race"
  // against other parts of the app that might be managing focus.
  setTimeout(() => {
    (el as HTMLElement).focus();
  }, 100);
};

// For the templates
declare module "vue" {
  interface GlobalDirectives {
    vFocus: typeof vFocus;
  }
}
