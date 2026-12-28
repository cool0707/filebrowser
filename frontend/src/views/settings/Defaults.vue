<template>
  <div class="card-content">
    <p class="small">{{ t("settings.userDefaultsDescription") }}</p>
    <div class="settings-items">
      <SettingsButton
        v-for="item in items"
        :key="item.prompt"
        class="item"
        :name="item.title"
        @activate="open(item)"
      />
    </div>
  </div>
</template>

<script setup vapor>
import { computed } from "vue";
import { useI18n } from "@/i18n/index.ts";
import { mutations } from "@/store/index.ts";
import SettingsButton from "@/components/settings/SettingsButton.vue";

const { t } = useI18n();

const items = computed(() => [
  { prompt: "user-defaults", title: t("settings.userDefaults") },
  { prompt: "sidebar-link-defaults", title: t("sidebar.sidebarLinkDefaults") },
  { prompt: "tool-access-defaults", title: t("tools.toolAccessDefaults") },
  { prompt: "share-defaults", title: t("share.shareDefaults") },
]);

function open({ prompt, title }) {
  mutations.showPrompt({ name: prompt, props: { title: `${t("settings.defaults")}: ${title}` } });
}
</script>
