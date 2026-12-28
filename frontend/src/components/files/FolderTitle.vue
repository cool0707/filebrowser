<template>
  <div class="folder-title">
    <PickMenu :label="current?.name ?? ''" :groups="groups" @pick="go">
      <span class="folder-name">{{ current?.name }}</span>
      <i class="material-symbols">keyboard_arrow_down</i>
    </PickMenu>
  </div>
</template>

<script setup vapor lang="ts">
import { computed } from "vue";
import { useRouter } from "vue-router";
import PickMenu, { type PickItem } from "@/components/PickMenu.vue";
import { useI18n } from "@/i18n/index.ts";
import { getters, state } from "@/store/index.ts";
import { archiveLinks } from "@/utils/archiveTree.ts";
import { type FolderLink, folderLinks } from "@/utils/folderLinks.ts";

defineOptions({ name: "FolderTitle" });

const { t } = useI18n();
const router = useRouter();

const allSources = computed(() => ({ name: t("general.home"), url: "/files/", path: "" }));

/** Home, then every folder down to the open one */
const links = computed<(FolderLink & { icon?: string })[]>(() => {
  if (getters.isHome()) return [allSources.value];
  if (getters.isRecent()) return [allSources.value, { name: t("general.recentlyUpdated"), url: "/recent", path: "", icon: "schedule" }];
  const isShare = getters.isShare();
  const base = isShare ? getters.sharePathBase() : `/files/${state.req.source}/`;
  const home = (isShare ? state.shareInfo?.title : state.req.source) || t("general.home");
  const top = { name: home, url: base, path: "/" };
  const folders = [...(getters.hasHome() ? [allSources.value] : []), top, ...folderLinks(state.req.path ?? "", base)];
  if (getters.currentView() !== "archiveViewer") return folders;
  return [...folders.slice(0, -1), ...archiveLinks(state.req.name ?? "", state.route.path ?? "", state.route.query)];
});
const current = computed(() => links.value.at(-1));

const groups = computed<PickItem[][]>(() => [
  links.value.map((link, level) => ({
    id: link.url,
    label: link.name,
    icon: level === 0 ? "home" : (link.icon ?? "folder"),
    // Deep folders stop moving right, there is no room on a phone
    level: Math.min(level, 6),
    checked: link === current.value,
  })),
]);

function go(url: string) {
  if (url !== current.value?.url) void router.push(url);
}
</script>

<style scoped>
.folder-title {
  display: flex;
  flex: 1;
  min-width: 0;
}

.folder-title :deep(.pick-trigger) {
  height: 3em;
  padding: 0 var(--space-2);
}

.folder-name {
  min-width: 0;
  overflow: hidden;
  font-size: var(--text-lg);
  text-overflow: ellipsis;
  white-space: nowrap;
  font-weight: var(--weight-bold);
}

i {
  flex-shrink: 0;
  font-size: var(--symbol-lg);
  opacity: 0.7;
}
</style>
