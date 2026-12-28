<template>
  <div class="card-content">
    <p>{{ operation === 'copy' ? t("prompts.copyItemQuestion") : t("prompts.moveItemQuestion") }}</p>

    <div class="path-info">
      <div class="path-section">
        <strong>{{ t("general.path", { suffix: ':' }) }}</strong>
        <div class="path-display">
          <span class="path-item" v-for="(item, index) in sourceItems" :key="index">
            {{ item }}
          </span>
        </div>
      </div>

      <div class="path-section">
        <strong>{{ t("prompts.destinationPath") }}</strong>
        <div class="path-display">
          <span class="path-item" v-for="(item, index) in destinationItems" :key="index">
            {{ item }}
          </span>
        </div>
      </div>
    </div>
  </div>

  <DialogActions
    :confirm-label="operation === 'copy' ? t('general.copy') : t('general.move')"
    @confirm="confirm"
  />
</template>

<script setup vapor>
import { computed } from "vue";
import { useI18n } from "@/i18n/index.ts";
import { mutations } from "@/store/index.ts";
import { notifyMoveCopyFailure } from "@/utils/appNotifications.js";
import DialogActions from "@/components/DialogActions.vue";

const props = defineProps({
  promptId: {
    type: [String, Number],
    default: null,
  },
  operation: {
    type: String,
    required: true,
    validator: (value) => ["copy", "move"].includes(value),
  },
  items: {
    type: Array,
    required: true,
  },
  onConfirm: {
    type: Function,
    required: true,
  },
});

const { t } = useI18n();

const sourceItems = computed(() => props.items.map(item => {
  const source = item.fromSource || '';
  const path = item.from || '';
  return source ? `${source}${path}` : path;
}));

const destinationItems = computed(() => props.items.map(item => {
  const source = item.toSource || '';
  const path = item.to || '';
  return source ? `${source}${path}` : path;
}));

async function confirm() {
  try {
    await props.onConfirm();
    mutations.closeTopPrompt();
  } catch (error) {
    notifyMoveCopyFailure(error);
  }
}
</script>

<style scoped>
.path-info {
  margin-top: var(--space-4);
  display: flex;
  flex-direction: column;
  gap: var(--space-4);
}

.path-section {
  display: flex;
  flex-direction: column;
  gap: var(--space-2);
}

.path-display {
  display: flex;
  flex-direction: column;
  gap: var(--space-1);
  padding: var(--space-3);
  background-color: var(--surfaceSecondary);
  border-radius: var(--radius-sm);
  max-height: 150px;
  overflow-y: auto;
}

.path-item {
  font-family: monospace;
  font-size: var(--text-sm);
  word-break: break-all;
  padding: var(--space-1) 0;
  color: var(--textPrimary);
}
</style>

