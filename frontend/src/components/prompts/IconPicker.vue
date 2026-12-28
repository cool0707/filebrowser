<template>
  <div class="card-content">
    <p>{{ t('sidebar.pickIconDescription') }}</p>

    <!-- External Link -->
    <div class="external-link-banner">
      <i class="material-symbols">open_in_new</i>
      <span>{{ t('tools.materialIconPicker.browseFullLibrary') }}</span>
      <a href="https://fonts.google.com/icons" target="_blank" rel="noopener noreferrer">
        {{ t('tools.materialIconPicker.iconLibraryUrl') }}
      </a>
    </div>

    <IconGrid compact :limit="150" @pick="selectIcon" />
  </div>

  <DialogActions no-confirm />
</template>

<script setup vapor lang="ts">
import { useI18n } from "@/i18n/index.ts";
import DialogActions from "@/components/DialogActions.vue";
import IconGrid from "@/components/IconGrid.vue";
import { mutations } from "@/store/index.ts";

const props = defineProps<{ promptId?: string | number; onSelect: (name: string) => void }>();
defineOptions({ name: "IconPicker" });

const { t } = useI18n();

function selectIcon(name: string) {
  props.onSelect(name);
  mutations.closeTopPrompt();
}
</script>

<style scoped>
.card-content {
  overflow-y: auto;
}

/* External Link Banner */
.external-link-banner {
  display: flex;
  align-items: center;
  gap: var(--space-2);
  padding: var(--space-2) var(--space-4); /* Use button padding */
  background: var(--surfaceSecondary);
  border: 1px solid var(--divider);
  border-radius: var(--radius-md);
  margin-bottom: var(--space-4);
  font-size: var(--text-sm);
  color: var(--textSecondary);
}

.external-link-banner .material-symbols {
  font-size: var(--symbol-md);
  color: var(--primaryColor);
}

.external-link-banner a {
  color: var(--primaryText);
  text-decoration: none;
  font-weight: var(--weight-normal);
  margin-left: auto;
}

.external-link-banner a:hover {
  text-decoration: underline;
}
</style>
