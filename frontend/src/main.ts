import { createApp, type Directive, vaporInteropPlugin } from "vue";
import i18n from "@/i18n/index.ts";
import { state, getters } from "@/store/index.ts";
// biome-ignore lint/correctness/noUnresolvedImports: disabled temporarily
import App from "./App.vue";
import { vFocus } from "./directives.ts";
import { router } from "./router/index.ts";

import "./css/styles.css";
import { initPwaInstall } from "@/utils/pwaInstall.js";
import { defaultDarkMode, syncDocumentTheme, watchSystemTheme } from "@/utils/theme.js";
import { initViewportLayoutListener } from "@/utils/viewport.js";

initPwaInstall();
initViewportLayoutListener();
syncDocumentTheme(defaultDarkMode());
// Live-update the theme when the OS switches appearance while in "auto" mode.
watchSystemTheme((systemDark: boolean) => {
  // The store is reactive, so updating this snapshot re-renders everything bound
  // to isDarkMode (sidebar toggle icon, active highlight) as well as the document.
  state.systemDark = systemDark;
  syncDocumentTheme(getters.isDarkMode());
});

const app = createApp(App);

// Vapor components and the router/i18n ones, which still use the virtual DOM, can be mixed
app.use(vaporInteropPlugin);
// Install additionals
app.use(i18n);
app.use(router);

// Provide state to the entire application
app.provide("state", state);

// provide v-focus for components
app.directive("focus", vFocus as unknown as Directive);

void router.isReady().then(() => app.mount("#app"));
