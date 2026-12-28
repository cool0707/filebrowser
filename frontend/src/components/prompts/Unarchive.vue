<template>
  <ArchiveDialog
    v-model:busy="isLoading"
    v-model:dest-path="destPath"
    v-model:dest-source="destSource"
    v-model:delete-after="deleteAfter"
    :message="$t('prompts.unarchiveMessage')"
    :destination-label="$t('prompts.unarchiveDestination')"
    destination-aria-label="unarchive-destination"
    :confirm-label="$t('prompts.unarchive')"
    :confirm-disabled="!encodingReady"
    :source="itemSource"
    :browse-path="parentPath"
    :new-folder-name="defaultNewDirName"
    @confirm="submit"
  >
    <section v-if="isZip" class="encoding-options" aria-live="polite">
      <label for="zip-filename-encoding" class="prompts-label">{{ $t("prompts.zipFilenameEncoding") }}</label>
      <p v-if="encodingLoading">{{ $t("prompts.zipEncodingLoading") }}</p>
      <template v-else-if="encodingError">
        <p role="alert">{{ $t("prompts.zipEncodingError") }}</p>
        <button type="button" class="button button--flat" @click="loadEncodingPreview">
          {{ $t("prompts.zipEncodingRetry") }}
        </button>
      </template>
      <template v-else>
        <ExpandDropdown
          v-model="filenameEncoding"
          input-id="zip-filename-encoding"
          :options="encodingOptions"
          :default-placeholder-if-empty="$t('prompts.zipEncodingChoose')"
          :aria-label="$t('prompts.zipFilenameEncoding')"
        />
        <p>{{ $t("prompts.zipEncodingHint") }}</p>
        <template v-if="filenamePreview.length">
          <p class="prompts-label">{{ $t("prompts.zipFilenamePreview") }}</p>
          <ul class="filename-preview">
            <li v-for="(name, index) in filenamePreview" :key="index">{{ name }}</li>
          </ul>
        </template>
        <p v-else-if="!encodingCandidates.length" role="alert">{{ $t("prompts.zipEncodingUnavailable") }}</p>
      </template>
    </section>
  </ArchiveDialog>
</template>

<script>
import { state, mutations, getters } from "@/store/index.ts";
import { url } from "@/utils/index.ts";
import { notify } from "@/notify/index.ts";
import { resourcesApi } from "@/api/index.js";
import { goToItemNotificationButton } from "@/utils/notificationActions.js";
import ArchiveDialog from "@/components/prompts/ArchiveDialog.vue";
import ExpandDropdown from "@/components/settings/ExpandDropdown.vue";

export default {
  name: "unarchive",
  components: { ArchiveDialog, ExpandDropdown },
  props: {
    promptId: {
      type: [String, Number],
      default: null,
    },
    item: {
      type: Object,
      required: true,
    },
  },
  data() {
    return {
      destPath: "/",
      destSource: null,
      deleteAfter: state.user?.deleteAfterArchive === true,
      isLoading: false,
      encodingLoading: true,
      encodingError: false,
      encodingCandidates: [],
      filenameEncoding: "",
      suggestedEncoding: "",
    };
  },
  mounted() {
    this.destPath = this.parentPath || "/";
    this.destSource = this.itemSource;
    if (this.isZip) void this.loadEncodingPreview();
  },
  computed: {
    isZip() {
      return (this.itemPath || "").toLowerCase().endsWith(".zip");
    },
    encodingReady() {
      return !this.isZip || (!this.encodingLoading && !this.encodingError && !!this.filenameEncoding);
    },
    encodingOptions() {
      return this.encodingCandidates.map(({ encoding }) => ({
        value: encoding,
        label: encoding === this.suggestedEncoding ? `${encoding} (${this.$t("prompts.zipEncodingSuggested")})` : encoding,
      }));
    },
    filenamePreview() {
      return this.encodingCandidates.find((candidate) => candidate.encoding === this.filenameEncoding)?.names || [];
    },
    itemSource() {
      return this.item.source || this.item.fromSource;
    },
    itemPath() {
      return this.item.path || this.item.from;
    },
    parentPath() {
      if (!this.itemPath) return "/";
      return `${url.removeLastDir(this.itemPath)}/`;
    },
    defaultNewDirName() {
      const name = this.item?.name || "";
      const lower = name.toLowerCase();
      if (lower.endsWith(".tar.gz")) return name.slice(0, -7);
      if (lower.endsWith(".tgz")) return name.slice(0, -4);
      if (lower.endsWith(".zip")) return name.slice(0, -4);
      return name;
    },
  },
  methods: {
    async loadEncodingPreview() {
      this.encodingLoading = true;
      this.encodingError = false;
      this.filenameEncoding = "";
      try {
        const result = await resourcesApi.unarchive({
          fromSource: this.itemSource,
          toSource: this.destSource || this.itemSource,
          path: this.itemPath,
          destination: this.destPath,
          preview: true,
        });
        this.encodingCandidates = result.candidates;
        this.suggestedEncoding = result.suggested;
        this.filenameEncoding = result.suggested;
      } catch {
        this.encodingError = true;
      } finally {
        this.encodingLoading = false;
      }
    },
    async submit() {
      if (!this.destPath || !this.encodingReady || this.isLoading) return;
      this.isLoading = true;
      try {
        const toSource = this.destSource || this.itemSource;
        await resourcesApi.unarchive({
          fromSource: this.itemSource,
          toSource: toSource !== this.itemSource ? toSource : undefined,
          path: this.itemPath,
          destination: this.destPath,
          deleteAfter: this.deleteAfter,
          ...(this.isZip && { filenameEncoding: this.filenameEncoding }),
        });
        mutations.setReload(true);
        mutations.closeTopPrompt();

        const destPath = this.destPath;
        const destSource = toSource;
        notify.showSuccess(this.$t("prompts.unarchiveSuccess"), {
          icon: "folder",
          buttons: destPath
            ? [
                goToItemNotificationButton(
                  this.$t("buttons.goToItem"),
                  destSource || state.shareInfo?.hash,
                  destPath,
                  getters.isShare()
                ),
              ]
            : undefined,
        });
      } catch (err) {
        console.error(err);
      } finally {
        this.isLoading = false;
      }
    },
  },
};
</script>

<style scoped>
.encoding-options {
  margin-top: var(--space-4);
}

.encoding-options label {
  display: block;
}

.filename-preview {
  max-height: 10em;
  overflow: auto;
  overflow-wrap: anywhere;
}
</style>
