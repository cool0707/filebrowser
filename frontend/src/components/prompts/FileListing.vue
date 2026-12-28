<template>
  <FileList
    v-bind="$attrs"
    :fileList="fileList"
    :title="title"
    :showFiles="showFiles"
    :showFolders="showFolders"
    :filterQuery="filterQuery"
  />
  <DialogActions no-cancel :confirm-label="$t('general.ok')" @confirm="close">
    <ListingFilter v-if="filterable" v-model="filterQuery" />
  </DialogActions>
</template>

<script>
import FileList from "@/components/files/FileList.vue";
import ListingFilter from "@/components/files/ListingFilter.vue";
import { mutations } from "@/store/index.ts";
import DialogActions from "@/components/DialogActions.vue";

export default {
  name: "file-list",
  components: { DialogActions, FileList, ListingFilter },
  inheritAttrs: false,
  props: {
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
  },
  data() {
    return {
      filterQuery: "",
    };
  },
  methods: {
    close() {
      mutations.closeTopPrompt(this.promptId ?? undefined);
    },
  },
};
</script>
