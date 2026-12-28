<template>
  <div class="tool">
    <div class="card-title">
      <p>{{ t('tools.materialIconPicker.description') }}</p>

      <!-- External Link Banner -->
      <a class="button button--outline" href="https://fonts.google.com/icons" target="_blank" rel="noopener noreferrer">
        <i class="material-symbols">open_in_new</i>
        <span>{{ t('tools.materialIconPicker.browseFullLibrary') }}</span>
      </a>
    </div>

    <IconGrid @pick="copyToClipboard" />
  </div>
</template>

<script setup vapor lang="ts">
import { onMounted } from "vue";
import IconGrid from "@/components/IconGrid.vue";
import { useI18n } from "@/i18n/index.ts";
import { copyToClipboard } from "@/utils/clipboard.js";
import { globalVars } from "@/utils/constants.ts";

defineOptions({ name: "MaterialIconPicker" });
const { t } = useI18n();

onMounted(() => {
  document.title = `${globalVars.name} - ${t("tools.title")} - ${t("tools.materialIconPicker.name")}`;
});
</script>

<style scoped>
/* External Link Banner */
a.button {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 500px;
  max-width: 100%;
  margin: auto;
}
</style>
