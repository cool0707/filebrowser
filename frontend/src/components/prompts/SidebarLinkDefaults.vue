<template>
  <div v-if="loading" class="card-content">
    <div class="loading-hint">{{ t("general.loading") }}</div>
  </div>

  <template v-else>
    <SidebarLinksEditor
      embedded
      mode="defaults"
      :model-value="items"
      :description="t('sidebar.sidebarLinkDefaultsHelp')"
      :disabled="!ready"
      :show-prompt-actions="false"
      @update:model-value="update"
      @sub-flow-change="linksInSubFlow = $event"
      @save="save"
    />
    <DialogActions v-if="!linksInSubFlow" :cancel-disabled="!ready" :confirm-disabled="!ready" @confirm="save" />
  </template>
</template>

<script setup vapor lang="ts">
import { useI18n } from "@/i18n/index.ts";
import { ref } from "vue";
import { getSidebarLinkDefaults, patchSidebarLinkDefaults } from "@/api/settings.js";
import DialogActions from "@/components/DialogActions.vue";
import SidebarLinksEditor from "@/components/sidebar/SidebarLinksEditor.vue";
import { useDefaultItems } from "@/composables/useDefaultItems.ts";

defineProps<{ promptId?: string | number }>();
defineOptions({ name: "sidebar-link-defaults" });

const { t } = useI18n();

interface DefaultLink {
  enabled: boolean;
  enforced: boolean;
  link: object;
}

const linksInSubFlow = ref(false);
const { items, loading, ready, update, save } = useDefaultItems<DefaultLink>({
  load: getSidebarLinkDefaults,
  save: patchSidebarLinkDefaults,
  parse: (item) => ({ enabled: !!item.enabled, enforced: !!item.enforced, link: { ...item.link } }),
});
</script>
