<template>
  <div v-if="visible" class="user-menu">
    <PickMenu align="end" :label="title" :title="title" :groups="groups" @pick="pick">
      <span class="user-avatar" :class="{ 'user-avatar--guest': isVisitor }">
        <i v-if="isVisitor" class="material-symbols">person</i>
        <template v-else>{{ initial }}</template>
      </span>
    </PickMenu>
  </div>
</template>

<script setup vapor lang="ts">
import { computed } from "vue";
import { useRoute, useRouter } from "vue-router";
import PickMenu, { type PickItem } from "@/components/PickMenu.vue";
import { useI18n } from "@/i18n/index.ts";
import { getters, mutations, state } from "@/store/index.ts";
import { logout } from "@/utils/auth.js";
import { globalVars } from "@/utils/constants.ts";
import { isGuestUser } from "@/utils/guestSettings.ts";
import { openSettings } from "@/utils/openSettings.ts";
import { encodedPath, removeLeadingSlash } from "@/utils/url.js";

defineOptions({ name: "UserMenu" });

const { t } = useI18n();
const route = useRoute();
const router = useRouter();

const username = computed(() => state.user?.username || "anonymous");
const isAnonymous = computed(() => username.value === "anonymous");
/** In guest mode everyone who has not logged in uses the guest user */
const isGuest = computed(() => isGuestUser(state.user));
const isVisitor = computed(() => isAnonymous.value || isGuest.value);
const title = computed(() => {
  if (isGuest.value) return t("general.guest");
  return isAnonymous.value ? t("general.anonymous") : username.value;
});
const initial = computed(() => Array.from(username.value)[0]?.toUpperCase() ?? "");

const canOpenSettings = computed(() => !isAnonymous.value && !state.user?.disableSettings);
// Who cannot open the settings has no other place to change the theme
const canToggleTheme = computed(
  () => !canOpenSettings.value && !["dark", "light"].includes(state.shareInfo?.enforceDarkLightMode ?? ""),
);

const groups = computed<PickItem[][]>(() => {
  const items: PickItem[] = [];
  if (isVisitor.value && !(getters.isShare() && state.shareInfo?.disableLoginOption)) {
    items.push({ id: "login", icon: "login", label: t("general.login") });
  }
  if (canOpenSettings.value) items.push({ id: "settings", icon: "settings", label: t("general.settings") });
  if (canToggleTheme.value) {
    items.push({ id: "theme", icon: getters.isDarkMode() ? "light_mode" : "dark_mode", label: t("index.toggleDark") });
  }
  if (!isVisitor.value && !globalVars.noAuth) {
    items.push({ id: "logout", icon: "exit_to_app", label: t("general.logout") });
  }
  return [items];
});

const visible = computed(() => {
  if (!state.user || groups.value[0]?.length === 0) return false;
  // Embedded without the sidebar, the page never had an account button
  if (globalVars.disableSidebar || (getters.isShare() && (!state.shareInfo || state.shareInfo.disableSidebar))) return false;
  return !getters.isPreviewView() || !!state.shareInfo?.singleFileShare;
});

function pick(id: string) {
  if (id === "login") void router.push({ path: "/login", query: { redirect: route.path } });
  else if (id === "settings") openSettings();
  else if (id === "theme") mutations.cycleDarkMode();
  else if (id === "logout") void logout(sharePath());
}

/** Logging out inside a share leads back to the open folder of the share */
function sharePath(): string | undefined {
  if (!getters.isShare() || !state.shareInfo?.hash) return undefined;
  const base = `${globalVars.baseURL}public/share/${state.shareInfo.hash}`;
  const path = state.req?.path && state.req.path !== "/" ? removeLeadingSlash(state.req.path) : "";
  return path ? `${base}/${encodedPath(path)}` : base;
}
</script>

<style scoped>
.user-menu {
  flex-shrink: 0;
}

.user-menu :deep(.pick-trigger) {
  padding: var(--space-1);
  border-radius: 50%;
}

.user-avatar {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 2rem;
  height: 2rem;
  border-radius: 50%;
  background: var(--primaryColor);
  color: var(--onPrimary);
  font-size: var(--text-base);
}

.user-avatar--guest {
  background: var(--surfaceSecondary);
  color: var(--textPrimary);
}

.user-avatar i {
  font-size: var(--symbol-lg);
}
</style>
