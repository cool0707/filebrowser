<template>
  <div class="card-content">
    <!-- Loading spinner overlay -->
    <!-- changed to v-show (for keep the loading spinner), otherwise the path showed in the prompt will be always "/" -->
    <OperationProgress v-show="isLoading" mode="placeholder" />
    <div v-show="!isLoading">
      <FileList
        ref="fileList"
        :hide-path-chrome="!isShareContext"
        :sortable="true"
        v-model:filter-query="filterQuery"
        @update:selected="updateDestination"
      >
        <template #sticky>
          <PathPickerButton
            v-if="!isShareContext"
            v-model:path="destPath"
            v-model:source="destSource"
            class="move-copy-path-picker"
            :show-files="false"
            :show-folders="true"
            :placeholder="t('sidebar.chooseSource')"
            @navigate="syncFileListFromPicker"
          />
        </template>
      </FileList>
    </div>
  </div>
  <FolderActions v-model:busy="isLoading" :file-list="() => fileListRef" :can-create="canCreateFolder">
    <template #start>
      <ListingFilter v-model="filterQuery" :disabled="isLoading" />
    </template>
    <button
      type="button"
      :disabled="destContainsSrc || needsDestination || isLoading"
      class="button button--flat"
      @click="performOperation"
      :aria-label="operation === 'move' ? t('general.move') : t('general.copy')"
      :title="needsDestination ? t('sidebar.chooseSource') : (operation === 'move' ? t('general.move') : t('general.copy'))"
    >
      {{ operation === 'move' ? t('general.move') : t('general.copy') }}
    </button>
  </FolderActions>
</template>

<script setup vapor>
import { computed, nextTick, onMounted, ref, useTemplateRef } from "vue";
import { useI18n } from "@/i18n/index.ts";
import { mutations, state, getters } from "@/store/index.ts";
import FileList from "../files/FileList.vue";
import { resourcesApi } from "@/api/index.js";
import buttons from "@/utils/buttons.js";
import { checkConflict } from "@/utils/upload.ts";
import { url } from "@/utils/index.ts";
import { notify } from "@/notify/index.ts";
import {
  notifyMoveCopyComplete,
  notifyOperationError,
  notifyMoveCopyFailure,
  extractMoveCopyErrorMessage,
} from "@/utils/appNotifications.js";
import { goToItemNotificationButton } from "@/utils/notificationActions.js";
import PathPickerButton from "@/components/files/PathPickerButton.vue";
import FolderActions from "@/components/prompts/FolderActions.vue";
import ListingFilter from "@/components/files/ListingFilter.vue";
import { eventBus } from "@/store/eventBus.ts";
import { removeFromFolderLists } from "@/utils/cache/listingCache.ts";
import OperationProgress from "@/components/OperationProgress.vue";

const props = defineProps({
  promptId: {
    type: [String, Number],
    default: null,
  },
  operation: {
    type: String,
    required: true,
    validator: (value) => ["move", "copy"].includes(value),
  },
  // When true, immediately shows loading state (for drag and drop operations)
  operationInProgress: {
    type: Boolean,
    default: false,
  },
  items: {
    type: Array,
    default: null,
  },
});

const { t } = useI18n();
const fileListRef = useTemplateRef("fileList");
const destPath = ref("/"); // Start at root of selected source
const destSource = ref(null); // Will be set by FileList component
const localItems = ref([]); // Will hold the items to operate on
const isLoading = ref(false); // Track loading state for spinner
const filterQuery = ref("");

const destContainsSrc = computed(() => {
  if (!destPath.value) {
    return false; // If dest is not set, we can't check containment
  }
  // Add null checks to prevent undefined errors
  if (!localItems.value || localItems.value.length === 0) {
    return false;
  }
  const itemPath = localItems.value[0]?.from;
  if (!itemPath) {
    return false; // If itemPath is undefined, we can't check containment
  }
  // For different sources, allow move to root path
  if (destSource.value !== localItems.value[0]?.fromSource) {
    return false;
  }
  // For move, prevent moving to the same directory, but for copy allow it.
  if (props.operation === "move") {
    const parentDir = `${url.removeLastDir(itemPath)}/`;
    // Only disable if moving to the exact same directory
    if (destPath.value === parentDir) {
      return true;
    }
  }
  // Prevent move/copy into itself or subdirectories (into itself too)
  return destPath.value.startsWith(`${itemPath}/`) || destPath.value === itemPath;
});

const canCreateFolder = computed(() => {
  const localDestSource =
    destSource.value || localItems.value[0]?.fromSource || state.req?.source;
  return getters.canCreateInSource(localDestSource);
});

const isShareContext = computed(() => getters.isShare());

/**
 * True when there is no source to fall back to and none has been chosen yet,
 * e.g. in advanced search, where the open request is the list of results and
 * has no source of its own. The user has to pick a destination first instead
 * of the items silently going to the root of the first item's source.
 */
const needsDestination = computed(() => !isShareContext.value && !destSource.value && !state.req?.source);

async function syncFileListFromPicker() {
  await nextTick();
  if (fileListRef.value && destSource.value && destPath.value) {
    fileListRef.value.jumpTo(destSource.value, destPath.value);
  }
}

function updateDestination(pathOrData) {
  // Handle both old format (just path) and new format (object with path and source)
  if (typeof pathOrData === 'string') {
    destPath.value = pathOrData;
    // For backward compatibility, keep the current source
    // This will be updated when FileList is modified to emit both
  } else if (pathOrData?.path) {
    destPath.value = pathOrData.path;
    // Update destSource from FileList's selection
    destSource.value = pathOrData.source;
  }
}

async function performOperation(event) {
  event.preventDefault();
  if (isLoading.value) {
    return;
  }
  isLoading.value = true; // Show loading spinner
  try {
    // Ensure destination source is set
    if (!destSource.value) {
      // If no destination source yet, use the source from the first item (or current source)
      destSource.value = localItems.value[0]?.fromSource || state.req.source;
    }
    // Build items with destination paths
    const itemsToProcess = localItems.value.map(item => {
      // Ensure proper path construction without double slashes
      const localDestPath = destPath.value.endsWith('/') ? destPath.value : `${destPath.value}/`;
      return {
        ...item,
        to: localDestPath + item.name,
        toSource: destSource.value,
      };
    });
    // Define the action function
    const action = async (shouldOverwrite, shouldRename) => {
      buttons.loading(props.operation);
      let result;
      if (getters.isShare()) {
        result = await resourcesApi.moveCopyPublic(getters.shareHash(), itemsToProcess, props.operation, shouldOverwrite, shouldRename);
      } else {
        result = await resourcesApi.moveCopy(itemsToProcess, props.operation, shouldOverwrite, shouldRename);
      }
      return result; // Return the result to check for failures
    };
    let conflict = false;
    let dstResp = null;
    if (getters.isShare()) {
      dstResp = await resourcesApi.fetchFilesPublic(destPath.value, getters.shareHash());
    } else {
      dstResp = await resourcesApi.fetchFiles(destSource.value, destPath.value);
    }
    conflict = checkConflict(itemsToProcess, dstResp.items);
    let overwrite = false;
    let rename = false;
    let result = null;

    if (conflict) {
      isLoading.value = false;
      // Check if any item is being copied/moved to itself
      const isSameFile = itemsToProcess.some(item => {
        const localDestPath = destPath.value.endsWith('/') ? destPath.value : `${destPath.value}/`;
        const targetPath = localDestPath + item.name;
        return item.from === targetPath && item.fromSource === destSource.value;
      });

      await new Promise((resolve, reject) => {
        mutations.showPrompt({
          name: "replace-rename",
          pinned: true,
          props: {
            isSameFile: isSameFile,
            operation: props.operation,
            destSource: destSource.value,
          },
          confirm: async (confirmEvent, option) => {
            overwrite = option === "overwrite";
            rename = option === "rename";
            confirmEvent.preventDefault();
            try {
              isLoading.value = true;
              result = await action(overwrite, rename);
              resolve(); // Resolve the promise if action succeeds
            } catch (err) {
              reject(err); // Reject the promise if an error occurs
            } finally {
              isLoading.value = false;
            }
          },
        });
      });
    } else {
      // Await the action call for non-conflicting cases
      result = await action(overwrite, rename);
    }

    // Check if there were any failures in the result
    const hasFailures = result?.failed && result.failed.length > 0;
    const hasSuccesses = result?.succeeded && result.succeeded.length > 0;

    if (hasFailures && !hasSuccesses) {
      const errorMessage = extractMoveCopyErrorMessage(
        { failed: result.failed },
        t("prompts.operationFailed"),
      );
      notify.showError(errorMessage);
      notifyOperationError(errorMessage);
      return;
    } else if (hasFailures && hasSuccesses) {
      // Partial failure - show warning and continue
      const failedCount = result.failed.length;
      const succeededCount = result.succeeded.length;
      notify.showError(
        t("prompts.partialSuccess", { succeeded: succeededCount, failed: failedCount })
      );
    }

    const movedItems = hasFailures
      ? localItems.value.filter(item =>
          (result.succeeded || []).some(done =>
            done.fromSource === item.fromSource && url.pathsMatch(done.fromPath, item.from)
          )
        )
      : localItems.value;
    if (props.operation === 'move') {
      mutations.removeFromSearchResults(
        movedItems.map(item => ({ source: item.fromSource, path: item.from }))
      );
    }

    // Determine if we should navigate (we can move items with fileTree context menu in previews)
    const shouldNavigate = getters.isPreviewView() && props.operation === 'move';
    let currentItemMoved = false;

    if (shouldNavigate) {
      for (const item of movedItems) {
        removeFromFolderLists({ source: item.fromSource, path: item.from });
      }
      currentItemMoved = movedItems.some(item =>
        item.from === state.req?.path && item.fromSource === state.req?.source
      );
    }

    if (shouldNavigate && currentItemMoved) {
      eventBus.emit('itemsMoved');
      mutations.closeTopPrompt(); // close conflict prompt
      mutations.closeTopPrompt(); // close moveCopy prompt

      if (!hasFailures || hasSuccesses) {
        notify.showSuccessToast(t("prompts.moveSuccess"));
        notifyMoveCopyComplete("move", localItems.value.length);
      }
      // Navigate next, previous or parent dir (like when deleting)
      const next = state.navigation.nextItem;
      const prev = state.navigation.previousItem;
      if (next) {
        url.goToItem(getters.isShare() ? getters.shareHash() : next.source, next.path, undefined, false, getters.isShare());
      } else if (prev) {
        url.goToItem(getters.isShare() ? getters.shareHash() : prev.source, prev.path, undefined, false, getters.isShare());
      } else {
        url.goToItem(getters.isShare() ? getters.shareHash() : state.req.source, url.removeLastDir(state.req.path), {}, false, getters.isShare());
      }
    } else {
      // Only close prompts and reload on success (or partial success)
      mutations.setReload(true);
      mutations.closeTopPrompt(); // close conflict prompt
      mutations.closeTopPrompt(); // close moveCopy prompt after conflict is resolved and file copied/moved
      mutations.setSearch(false); // close search if open

      // Only show success notification if there were no failures (or partial success was already shown)
      if (!hasFailures || hasSuccesses) {
        // Store destination info for the button action
        const localDestSource = destSource.value;
        const localDestPath = destPath.value;

        const buttonProps = {
          icon: "folder",
          buttons: localDestPath
            ? [
                goToItemNotificationButton(
                  t("buttons.goToItem"),
                  localDestSource || getters.shareHash(),
                  localDestPath,
                  getters.isShare()
                ),
              ]
            : undefined,
        };
        if (props.operation === "move") {
          notify.showSuccess(t("prompts.moveSuccess"), buttonProps);
          notifyMoveCopyComplete("move", localItems.value.length);
        } else {
          notify.showSuccess(t("prompts.copySuccess"), buttonProps);
          notifyMoveCopyComplete("copy", localItems.value.length);
        }
      }
    }
  } catch (error) {
    notifyMoveCopyFailure(error, t("prompts.operationFailed"));
  } finally {
    isLoading.value = false; // Hide loading spinner
  }
}

onMounted(() => {
  // If props.items is provided, use it. Otherwise use state
  if (props.items && props.items.length > 0) {
    localItems.value = props.items.map(item => ({
      from: item.path,
      fromSource: item.source,
      name: item.name,
      isDir: item.type === 'directory',
    }));
  } else if (state.isSearchActive) {
    // Add null checks to prevent undefined values
    if (state.selected[0]?.path) {
      localItems.value = [
        {
          from: state.selected[0].path,
          fromSource: state.selected[0].source,
          name: state.selected[0].name,
          isDir: state.selected[0].type === 'directory',
        },
      ];
    }
  } else {
    if (state.selected && state.req?.items) {
      for (const item of state.selected) {
        const reqItem = state.req.items.at(item);
        if (reqItem?.path) {
          localItems.value.push({
            from: reqItem.path,
            fromSource: state.req.source,
            name: reqItem.name,
            isDir: reqItem.type === 'directory',
          });
        }
      }
    }
  }
  if (props.operationInProgress) {
    isLoading.value = true;
  }
});
</script>
