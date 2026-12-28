<template>
  <div class="card-content share-picker-content">
    <div v-if="loading" class="share-picker-loading">
      <i class="material-symbols spin">progress_activity</i>
    </div>
    <Errors v-else-if="error" :errorCode="error.status" />
    <SettingsTable
      v-else
      :columns="columns"
      :items="shares"
      item-key="hash"
      default-sort-key="path"
      :aria-label="t('sidebar.chooseShare')"
      row-clickable
      @row-click="selectShare"
    >
      <template #cell-path="{ row }">
        <span class="share-path">{{ row.path }}</span>
        <span v-if="row.title" class="share-title">{{ row.title }}</span>
      </template>
      <template #cell-hash="{ row }">
        <code class="share-hash">{{ row.hash }}</code>
      </template>
      <template #cell-shareType="{ row }">
        {{ row.shareType || "normal" }}
      </template>
    </SettingsTable>
  </div>

  <DialogActions
    @cancel="onCancel"
    :confirm-label="t('general.select')"
    :confirm-disabled="!selectedHash"
    @confirm="confirmSelection"
  />
</template>

<script setup vapor>
import { computed, onBeforeUnmount, onMounted, ref } from "vue";
import { useI18n } from "@/i18n/index.ts";
import { shareApi } from "@/api/index.js";
import SettingsTable from "@/components/settings/Table.vue";
import Errors from "@/views/Errors.vue";
import { mutations } from "@/store/index.ts";
import { eventBus } from "@/store/eventBus.ts";
import DialogActions from "@/components/DialogActions.vue";

const props = defineProps({
  promptId: {
    type: [String, Number],
    default: null,
  },
  currentHash: {
    type: String,
    default: "",
  },
  selectionContextId: {
    type: String,
    default: null,
  },
});

const { t } = useI18n();

const shares = ref([]);
const loading = ref(true);
const error = ref(null);
const selectedHash = ref("");
const selectionFinished = ref(false);

const columns = computed(() => [
  { key: "path", label: t("general.path"), sortable: true },
  { key: "hash", label: t("general.hash"), sortable: true, narrow: true },
  { key: "shareType", label: t("general.type"), sortable: true, narrow: true },
]);

async function loadShares() {
  loading.value = true;
  error.value = null;
  try {
    shares.value = await shareApi.list();
  } catch (e) {
    error.value = e;
    shares.value = [];
  } finally {
    loading.value = false;
  }
}

function selectShare(row) {
  if (row?.hash) {
    selectedHash.value = row.hash;
  }
}

function onCancel() {
  selectionFinished.value = true;
  if (props.selectionContextId) {
    eventBus.emit("sharePickerCancelled", {
      selectionContextId: props.selectionContextId,
    });
  }
  mutations.closeTopPrompt();
}

function confirmSelection() {
  if (!selectedHash.value) {
    return;
  }
  selectionFinished.value = true;
  const share = shares.value.find((s) => s.hash === selectedHash.value);
  eventBus.emit("shareSelected", {
    selectionContextId: props.selectionContextId,
    hash: selectedHash.value,
    path: share?.path || "",
    title: share?.title || "",
  });
  mutations.closeTopPrompt();
}

onMounted(async () => {
  selectedHash.value = props.currentHash || "";
  await loadShares();
});

onBeforeUnmount(() => {
  if (props.selectionContextId && !selectionFinished.value) {
    eventBus.emit("sharePickerCancelled", {
      selectionContextId: props.selectionContextId,
    });
  }
});
</script>

<style scoped>
.share-picker-content {
  min-height: 12rem;
  max-height: min(70vh, 32rem);
  overflow: auto;
}

.share-picker-loading {
  display: flex;
  justify-content: center;
  align-items: center;
  min-height: 10rem;
}

.share-path {
  display: block;
  font-weight: var(--weight-normal);
}

.share-title {
  display: block;
  font-size: var(--text-sm);
  color: var(--textSecondary);
  margin-top: var(--space-half);
}

.share-hash {
  font-size: var(--text-xs);
  word-break: break-all;
}
</style>
