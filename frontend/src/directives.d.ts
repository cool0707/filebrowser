import type { Directive } from "vue";

// The directives main.ts registers, for the templates
declare module "vue" {
  interface GlobalDirectives {
    vFocus: Directive<HTMLElement>;
  }
}
