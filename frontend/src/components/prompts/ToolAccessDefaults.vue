<template>
  <div v-if="loading" class="card-content">
    <div class="loading-hint">{{ t("general.loading") }}</div>
  </div>

  <template v-else>
    <div class="card-content">
      <ToolsAccessEditor
        embedded
        :prompt-shell="false"
        mode="defaults"
        :model-value="items"
        :description="t('tools.toolAccessDefaultsHelp')"
        :disabled="!ready"
        :show-prompt-actions="false"
        @update:model-value="update"
      />
    </div>
    <DialogActions :cancel-disabled="!ready" :confirm-disabled="!ready" @confirm="save" />
  </template>
</template>

<script setup vapor lang="ts">
import { useI18n } from "@/i18n/index.ts";
import { getToolAccessDefaults, patchToolAccessDefaults } from "@/api/settings.js";
import DialogActions from "@/components/DialogActions.vue";
import ToolsAccessEditor from "@/components/tools/ToolsAccessEditor.vue";
import { useDefaultItems } from "@/composables/useDefaultItems.ts";
import { mutations } from "@/store/index.ts";

defineProps<{ promptId?: string | number }>();
defineOptions({ name: "tool-access-defaults" });

const { t } = useI18n();

interface DefaultTool {
  toolId: string;
  enabled: boolean;
  enforced: boolean;
}

const { items, loading, ready, update, save } = useDefaultItems<DefaultTool>({
  load: getToolAccessDefaults,
  save: patchToolAccessDefaults,
  parse: (item) => ({ toolId: item.toolId, enabled: !!item.enabled, enforced: !!item.enforced }),
  saved: async (saved) => {
    mutations.applyToolAccessDefaultsPolicy(saved);
    await mutations.syncToolAccessDefaultsPolicy();
  },
});
</script>
