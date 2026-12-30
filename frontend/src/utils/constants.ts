import i18n from "@/i18n/index.ts";
import { getIconClass } from "./material-symbols.js";

declare global {
  interface Window {
    // biome-ignore lint/suspicious/noExplicitAny: server-provided config, not yet typed
    globalVars?: any;
  }
}

const appConfigEl = document.querySelector('#app-config');
// biome-ignore lint/suspicious/noExplicitAny: server-provided config, not yet typed
const globalVars: any = appConfigEl?.textContent
  ? JSON.parse(appConfigEl.textContent)
  : window.globalVars;
if (typeof window !== 'undefined') {
  window.globalVars = globalVars;
}
const origin = window.location.origin;

const previewViews = [
  'preview',
  'markdownViewer',
  'epubViewer',
  'docViewer',
  'onlyOfficeEditor',
  'wopiEditor',
  'editor',
  'loading',
  'threeJsViewer',
  'archiveViewer',
  'memoViewer'
];

export interface Tool {
  id: string;
  name: string;
  description: string;
  icon: string;
  path: string;
  component: string;
}

// Translated on every call, so the names follow the current locale
const getTools = (): Tool[] => [
  {
    id: "sizeViewer",
    name: i18n.global.t("tools.sizeAnalyzer.name"),
    description: i18n.global.t("tools.sizeAnalyzer.description"),
    icon: "analytics",
    path: "/tools/sizeViewer",
    component: "SizeViewer",
  },
  {
    id: "duplicateFinder",
    name: i18n.global.t("tools.duplicateFinder.name"),
    description: i18n.global.t("tools.duplicateFinder.description"),
    icon: "content_copy",
    path: "/tools/duplicateFinder",
    component: "DuplicateFinder",
  },
  {
    id: "advancedSearch",
    name: i18n.global.t("tools.advancedSearch.name"),
    description: i18n.global.t("tools.advancedSearch.description"),
    icon: "manage_search",
    path: "/tools/advancedSearch",
    component: "AdvancedSearch",
  },
  {
    id: "materialIconPicker",
    name: i18n.global.t("tools.materialIconPicker.name"),
    description: i18n.global.t("tools.materialIconPicker.description"),
    icon: "interests",
    path: "/tools/materialIconPicker",
    component: "MaterialIconPicker",
  },
  {
    id: "fileWatcher",
    name: i18n.global.t("tools.fileWatcher.name"),
    description: i18n.global.t("tools.fileWatcher.description"),
    icon: "visibility",
    path: "/tools/fileWatcher",
    component: "FileWatcher",
  },
  {
    id: "activityViewer",
    name: i18n.global.t("tools.activityViewer.name"),
    description: i18n.global.t("tools.activityViewer.description"),
    icon: "monitoring",
    path: "/tools/activityViewer",
    component: "ActivityViewer",
  },
];

// Resolve tools lazily each call so locale and new registrations stay accurate
const tools = () => getTools();

export {
  getIconClass, // Re-exported from material-symbols.js for convenience
  globalVars,
  origin,
  previewViews,
  tools,
};
