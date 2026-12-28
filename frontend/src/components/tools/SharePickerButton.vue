<template>
  <div class="share-picker-field">
    <div
      role="button"
      tabindex="0"
      :aria-label="resolvedAriaLabel"
      class="searchContext clickable button button--outline unified-share-picker"
      @click="openPicker"
      @keydown.enter.prevent="openPicker"
      @keydown.space.prevent="openPicker"
    >
      {{ buttonLabel }}
    </div>
    <button
      v-if="shareHash"
      type="button"
      class="button button--outline share-clear"
      :aria-label="allSharesLabel"
      :title="allSharesLabel"
      @click="clearSelection"
    >
      <i class="material-symbols">close</i>
    </button>
  </div>
</template>

<script setup vapor>
import { computed, onBeforeUnmount, onMounted, ref, watch } from "vue";
import { useI18n } from "@/i18n/index.ts";
import { shareApi } from "@/api/index.js";
import { mutations } from "@/store/index.ts";
import { eventBus } from "@/store/eventBus.ts";

const props = defineProps({
  shareHash: {
    type: String,
    default: "",
  },
  ariaLabel: {
    type: String,
    default: undefined,
  },
  placeholder: {
    type: String,
    default: undefined,
  },
});

const emit = defineEmits({
  "update:shareHash": (hash) => typeof hash === "string",
  selected: () => true,
});

function normalizeContextId() {
  return `share-picker-btn-${Date.now()}-${Math.random().toString(36).slice(2, 11)}`;
}

const { t } = useI18n();

const pendingContextId = ref(null);
const selectedLabel = ref("");

const allSharesLabel = computed(() => t("general.allShares"));
const resolvedAriaLabel = computed(() => props.ariaLabel || buttonLabel.value);

const buttonLabel = computed(() => {
  if (props.shareHash) {
    if (selectedLabel.value) {
      return selectedLabel.value;
    }
    return props.shareHash;
  }
  const placeholder = props.placeholder;
  if (placeholder !== undefined && placeholder !== null && placeholder !== "") {
    return placeholder;
  }
  return t("sidebar.chooseShare");
});

function formatShareLabel(share) {
  if (!share) {
    return "";
  }
  const path = share.path || "";
  const title = share.title || "";
  if (title) {
    return `${path} (${title})`;
  }
  return path || share.hash || "";
}

async function syncLabelFromHash(hash) {
  if (!hash) {
    selectedLabel.value = "";
    return;
  }
  const requestedHash = hash;
  try {
    const shares = await shareApi.list();
    if (requestedHash !== props.shareHash) {
      return;
    }
    const share = shares.find((item) => item.hash === requestedHash);
    selectedLabel.value = formatShareLabel(share) || requestedHash;
  } catch {
    if (requestedHash !== props.shareHash) {
      return;
    }
    selectedLabel.value = requestedHash;
  }
}

function openPicker() {
  pendingContextId.value = normalizeContextId();
  mutations.showPrompt({
    name: "sharePicker",
    props: {
      currentHash: props.shareHash,
      selectionContextId: pendingContextId.value,
      title: t("sidebar.chooseShare"),
    },
  });
}

function onShareSelected(data) {
  if (!pendingContextId.value || !data) {
    return;
  }
  if (data.selectionContextId !== pendingContextId.value) {
    return;
  }
  pendingContextId.value = null;
  if (typeof data.hash === "string") {
    emit("update:shareHash", data.hash);
    selectedLabel.value = formatShareLabel({
      hash: data.hash,
      path: data.path,
      title: data.title,
    }) || data.hash;
  }
  emit("selected");
}

function onSharePickerCancelled(data) {
  if (!pendingContextId.value || !data) {
    return;
  }
  if (data.selectionContextId !== pendingContextId.value) {
    return;
  }
  pendingContextId.value = null;
}

function clearSelection() {
  selectedLabel.value = "";
  emit("update:shareHash", "");
  emit("selected");
}

watch(() => props.shareHash, (hash) => {
  if (!hash) {
    selectedLabel.value = "";
    return;
  }
  void syncLabelFromHash(hash);
}, { immediate: true });

onMounted(() => {
  eventBus.on("shareSelected", onShareSelected);
  eventBus.on("sharePickerCancelled", onSharePickerCancelled);
});

onBeforeUnmount(() => {
  eventBus.off("shareSelected", onShareSelected);
  eventBus.off("sharePickerCancelled", onSharePickerCancelled);
});
</script>

<style scoped>
.share-picker-field {
  display: flex;
  align-items: stretch;
  gap: var(--space-1);
  max-width: 100%;
}

.unified-share-picker {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: flex-start;
  min-width: 0;
  overflow-wrap: break-word;
  box-sizing: border-box;
}

.share-clear {
  flex-shrink: 0;
  padding: var(--space-1);
  min-width: unset;
}

.share-clear .material-symbols {
  font-size: var(--symbol-sm);
}
</style>
