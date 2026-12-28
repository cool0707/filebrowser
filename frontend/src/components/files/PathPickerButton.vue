<template>
  <div
    :aria-label="resolvedAriaLabel"
    tabindex="0"
    role="button"
    class="searchContext input clickable unified-path-picker"
    @click="openPicker"
    @keydown.enter.prevent="openPicker"
    @keydown.space.prevent="openPicker"
  >
    {{ buttonLabel }}
  </div>
</template>

<script setup vapor>
import { computed, onBeforeUnmount, onMounted, ref } from "vue";
import { useI18n } from "@/i18n/index.ts";
import { mutations, state } from "@/store/index.ts";
import { eventBus } from "@/store/eventBus.ts";

const props = defineProps({
  path: {
    type: String,
    default: "/",
  },
  source: {
    type: String,
    default: "",
  },
  ariaLabel: {
    type: String,
    default: undefined,
  },
  /** i18n or plain string when nothing chosen yet. */
  placeholder: {
    type: String,
    default: undefined,
  },
  showFiles: {
    type: Boolean,
    default: false,
  },
  showFolders: {
    type: Boolean,
    default: true,
  },
  hideDestinationSource: {
    type: Boolean,
    default: false,
  },
  requireFileSelection: {
    type: Boolean,
    default: false,
  },
  allowedFileTypes: {
    type: Array,
    default: null,
  },
  listTitle: {
    type: String,
    default: null,
  },
});

const emit = defineEmits({
  "update:path": (path) => typeof path === "string",
  "update:source": (source) => typeof source === "string",
  navigate: () => true,
});

function normalizeContextId() {
  return `path-picker-btn-${Date.now()}-${Math.random().toString(36).slice(2, 11)}`;
}

const { t } = useI18n();

const pendingContextId = ref(null);

const resolvedAriaLabel = computed(() => {
  if (props.ariaLabel) {
    return props.ariaLabel;
  }
  return buttonLabel.value;
});

const buttonLabel = computed(() => {
  const hasSource = typeof props.source === "string" && props.source.length > 0;
  const p =
    typeof props.path === "string" && props.path.length > 0 ? props.path : "/";
  if (!hasSource) {
    return (
      props.placeholder !== undefined && props.placeholder !== null && props.placeholder !== ""
        ? props.placeholder
        : t("tools.fileWatcher.chooseFile")
    );
  }
  return `${p} (${props.source})`;
});

function openPicker() {
  const currentPath =
    typeof props.path === "string" && props.path.length > 0 ? props.path : "/";
  const currentSource =
    (typeof props.source === "string" && props.source.length > 0
      ? props.source
      : state.sources.current) || Object.keys(state.sources.info || {})[0] || "";
  pendingContextId.value = normalizeContextId();
  mutations.showPrompt({
    name: "pathPicker",
    props: {
      currentPath,
      currentSource,
      showFiles: props.showFiles,
      showFolders: props.showFolders,
      hideDestinationSource: props.hideDestinationSource,
      requireFileSelection: props.requireFileSelection,
      allowedFileTypes: props.allowedFileTypes,
      listTitle: props.listTitle,
      selectionContextId: pendingContextId.value,
    },
  });
}

function onPathSelected(data) {
  if (!pendingContextId.value || !data) {
    return;
  }
  if (data.selectionContextId !== pendingContextId.value) {
    return;
  }
  pendingContextId.value = null;
  if (typeof data.path === "string") {
    emit("update:path", data.path);
  }
  if (typeof data.source === "string") {
    emit("update:source", data.source);
  }
  emit("navigate");
}

function onPathPickerCancelled(data) {
  if (!pendingContextId.value || !data) {
    return;
  }
  if (data.selectionContextId !== pendingContextId.value) {
    return;
  }
  pendingContextId.value = null;
}

onMounted(() => {
  eventBus.on("pathSelected", onPathSelected);
  eventBus.on("pathPickerCancelled", onPathPickerCancelled);
});

onBeforeUnmount(() => {
  eventBus.off("pathSelected", onPathSelected);
  eventBus.off("pathPickerCancelled", onPathPickerCancelled);
});
</script>

<style scoped>
.unified-path-picker {
  display: flex;
  align-items: center;
  justify-content: flex-start;
  max-width: 100%;
  min-width: 0;
  overflow-wrap: break-word;
  box-sizing: border-box;
}

/* .button removes the outline, so keyboard focus needs its own indicator. */
.unified-path-picker:focus-visible {
  outline: 2px solid var(--primaryColor);
  outline-offset: 2px;
}
</style>
