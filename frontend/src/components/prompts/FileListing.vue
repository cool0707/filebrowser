<template>
  <FileList
    v-bind="$attrs"
    :fileList="fileList"
    :title="title"
    :showFiles="showFiles"
    :showFolders="showFolders"
    :filterQuery="filterQuery"
  />
  <DialogActions no-cancel :confirm-label="t('general.ok')" @confirm="close">
    <ListingFilter v-if="filterable" v-model="filterQuery" />
  </DialogActions>
</template>

<script setup vapor>
import { ref } from "vue";
import { useI18n } from "@/i18n/index.ts";
import FileList from "@/components/files/FileList.vue";
import ListingFilter from "@/components/files/ListingFilter.vue";
import { mutations } from "@/store/index.ts";
import DialogActions from "@/components/DialogActions.vue";

const props = defineProps({
  promptId: {
    type: [String, Number],
    default: null,
  },
  fileList: {
    type: Array,
    required: false
  },
  title: {
    type: String,
    default: null
  },
  showFiles: {
    type: Boolean,
    default: true
  },
  showFolders: {
    type: Boolean,
    default: false
  },
  filterable: {
    type: Boolean,
    default: false
  },
});

defineOptions({ inheritAttrs: false });

const { t } = useI18n();

const filterQuery = ref("");

function close() {
  mutations.closeTopPrompt(props.promptId ?? undefined);
}
</script>
