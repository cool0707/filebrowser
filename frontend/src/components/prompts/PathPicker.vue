<template>
  <div class="card-content">
    <FileList @update:selected="updateSelection" :browseSource="listBrowseSource"
      :browse-path="initialBrowsePath" :hide-destination-source="hideDestinationSource" :showFiles="showFiles"
      :showFolders="showFolders" :require-file-selection="requireFileSelection"
      :allowed-file-types="allowedFileTypes" :title="listTitle" v-model:filter-query="filterQuery">
    </FileList>
  </div>

  <DialogActions
    @cancel="onCancel"
    :confirm-label="t('general.select')"
    :confirm-disabled="requireFileSelection && !selectionIsValid"
    @confirm="confirmSelection"
  >
    <template #start>
      <ListingFilter v-model="filterQuery"/>
    </template>
  </DialogActions>
</template>

<script setup vapor>
import { computed, onBeforeUnmount, onMounted, ref } from "vue";
import { useI18n } from "@/i18n/index.ts";
import { mutations, getters } from "@/store/index.ts";
import FileList from "../files/FileList.vue";
import ListingFilter from "@/components/files/ListingFilter.vue";
import { eventBus } from "@/store/eventBus.ts";
import DialogActions from "@/components/DialogActions.vue";

const props = defineProps({
  promptId: {
    type: [String, Number],
    default: null,
  },
  currentPath: {
    type: String,
    default: "/",
  },
  currentSource: {
    type: String,
    default: "",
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
  /** When set, included on pathSelected so listeners can tell this pick apart from other pickers. */
  selectionContextId: {
    type: String,
    default: null,
  },
  requireFileSelection: {
    type: Boolean,
    default: false,
  },
  allowedFileTypes: {
    type: Array,
    default: null,
  },
  /** Shown by FileList when set (e.g. share banner/favicon picker). */
  listTitle: {
    type: String,
    default: null,
  },
});

const { t } = useI18n();

const selectedPath = ref("/");
const selectedSource = ref("");
/** From FileList when requireFileSelection is true (valid file picked). */
const selectionIsValid = ref(false);
/** True after confirm or explicit cancel — used to avoid duplicate cancel events. */
const selectionFinished = ref(false);
const filterQuery = ref("");

const listBrowseSource = computed(() => getters.isShare() ? null : props.currentSource);

const initialBrowsePath = computed(() => {
  const p = props.currentPath;
  if (p && typeof p === "string" && p.length > 0) {
    return p;
  }
  return "/";
});

function onCancel() {
  selectionFinished.value = true;
  if (props.selectionContextId) {
    eventBus.emit("pathPickerCancelled", {
      selectionContextId: props.selectionContextId,
    });
  }
  mutations.closeTopPrompt();
}

function updateSelection(pathOrData) {
  // Handle both old format (just path) and new format (object with path and source)
  if (typeof pathOrData === 'string') {
    selectedPath.value = pathOrData;
    selectionIsValid.value = !props.requireFileSelection;
  } else if (pathOrData?.path) {
    selectedPath.value = pathOrData.path;
    selectedSource.value = pathOrData.source;
    if (Object.hasOwn(pathOrData, 'isValid')) {
      selectionIsValid.value = !!pathOrData.isValid;
    } else {
      selectionIsValid.value = !props.requireFileSelection;
    }
  }
}

function confirmSelection() {
  if (props.requireFileSelection && !selectionIsValid.value) {
    return;
  }
  selectionFinished.value = true;
  const payload = {
    path: selectedPath.value,
    source: selectedSource.value,
  };
  if (props.selectionContextId) {
    payload.selectionContextId = props.selectionContextId;
  }
  eventBus.emit("pathSelected", payload);
  mutations.closeTopPrompt();
}

onMounted(() => {
  // Initialize with current values
  selectedPath.value = props.currentPath || "/";
  selectedSource.value = props.currentSource || "";
  selectionIsValid.value = !props.requireFileSelection;
});

onBeforeUnmount(() => {
  if (
    props.selectionContextId &&
    !selectionFinished.value
  ) {
    eventBus.emit("pathPickerCancelled", {
      selectionContextId: props.selectionContextId,
    });
  }
});
</script>

<style scoped>
.card-content {
  min-height: 300px;
}
</style>
