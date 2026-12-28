<template>
  <ArchiveDialog
    v-model:busy="creating"
    v-model:dest-path="destPath"
    v-model:dest-source="destSource"
    v-model:delete-after="deleteAfter"
    :message="$t('prompts.archiveMessage')"
    :destination-label="$t('prompts.archiveDestination')"
    destination-aria-label="archive-destination"
    :confirm-label="$t('prompts.archive')"
    :source="source"
    :browse-path="currentPath"
    @confirm="submit"
  >
    <p class="prompts-label">{{ $t("prompts.archiveName") }}</p>
    <input
      v-model.trim="archiveName"
      class="input"
      type="text"
      :placeholder="defaultArchiveName"
    />
    <p class="prompts-label">{{ $t("general.format", { suffix: ":" }) }}</p>
    <ExpandDropdown
      v-model="format"
      :options="formatOptions"
      :aria-label="$t('general.format')"
    />
    <p v-if="format === 'tar.gz'" class="prompts-label">{{ $t("prompts.archiveCompression") }}</p>
    <input
      v-if="format === 'tar.gz'"
      v-model.number="compression"
      class="input"
      type="number"
      min="0"
      max="9"
    />
  </ArchiveDialog>
</template>

<script>
import { state, mutations, getters } from "@/store/index.ts";
import { notify } from "@/notify/index.ts";
import { resourcesApi } from "@/api/index.js";
import { goToItemNotificationButton } from "@/utils/notificationActions.js";
import ArchiveDialog from "@/components/prompts/ArchiveDialog.vue";
import ExpandDropdown from "@/components/settings/ExpandDropdown.vue";

export default {
  name: "archive",
  components: { ArchiveDialog, ExpandDropdown },
  props: {
    promptId: {
      type: [String, Number],
      default: null,
    },
    items: {
      type: Array,
      required: true,
    },
    source: {
      type: String,
      required: true,
    },
    currentPath: {
      type: String,
      default: "/",
    },
  },
  data() {
    return {
      destPath: "/",
      destSource: null,
      archiveName: "",
      format: "zip",
      compression: 0,
      creating: false,
      deleteAfter: state.user?.deleteAfterArchive === true,
    };
  },
  mounted() {
    if (this.currentPath) {
      this.destPath = this.currentPath.replace(/\/+$/, "") || "/";
      if (!this.destPath.startsWith("/")) this.destPath = `/${this.destPath}`;
    }
  },
  computed: {
    formatOptions() {
      return [
        { value: "zip", label: "zip" },
        { value: "tar.gz", label: "tar.gz" },
      ];
    },
    defaultArchiveName() {
      return this.format === "tar.gz" ? "archive.tar.gz" : "archive.zip";
    },
    fullDestination() {
      const name = this.archiveName || this.defaultArchiveName;
      const base = (this.destPath || "/").replace(/\/+$/, "");
      const path = base === "" ? `/${name}` : `${base}/${name}`;
      return path.replace(/\/+/g, "/");
    },
  },
  methods: {
    async submit() {
      if (!this.destPath) return;
      this.creating = true;
      try {
        let dest = this.fullDestination;
        const ext = this.format === "tar.gz" ? ".tar.gz" : ".zip";
        if (!dest.endsWith(".zip") && !dest.endsWith(".tar.gz") && !dest.endsWith(".tgz")) {
          dest = dest + ext;
        }
        const payload = {
          fromSource: this.source,
          paths: this.items.map((it) => (typeof it === "string" ? it : it.path)),
          destination: dest,
          format: this.format,
          compression: this.compression,
        };
        if (this.destSource && this.destSource !== this.source) {
          payload.toSource = this.destSource;
        }
        if (this.deleteAfter) {
          payload.deleteAfter = true;
        }
        await resourcesApi.createArchive(payload);
        mutations.setReload(true);
        mutations.closeTopPrompt();

        const destSource = this.destSource || this.source;
        const archivePath = dest;
        notify.showSuccess(this.$t("prompts.archiveSuccess"), {
          icon: "folder",
          buttons: archivePath
            ? [
                goToItemNotificationButton(
                  this.$t("buttons.goToItem"),
                  destSource,
                  archivePath,
                  getters.isShare()
                ),
              ]
            : undefined,
        });
      } catch (err) {
        console.error(err);
      } finally {
        this.creating = false;
      }
    },
  },
};
</script>
