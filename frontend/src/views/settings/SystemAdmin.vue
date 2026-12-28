<template>
  <div class="card-content">
    <div class="settings-items">
      <SettingsButton class="item" :name="t('settings.configViewerOpen')" @activate="openConfigViewerPrompt" />
    </div>
  </div>
</template>

<script setup vapor>
import { useI18n } from "@/i18n/index.ts";
import { mutations } from "@/store/index.ts";
import SettingsButton from "@/components/settings/SettingsButton.vue";

const { t } = useI18n();

function openConfigViewerPrompt() {
  mutations.showPrompt({
    name: "config-viewer",
    props: {
      title: t("settings.configViewer"),
    },
  });
}
</script>

<style scoped>
.card-content {
  margin-top: var(--space-4);
}
</style>
