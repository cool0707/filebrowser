<template>
  <div class="card-content">
    <div class="settings-items">
      <div class="settings-number-input item">
        <div class="no-padding">
          <label for="maxConcurrentUpload">{{ $t("fileLoading.maxConcurrentUpload") }}</label>
        </div>
        <div>
          <input id="maxConcurrentUpload" @change="updateSettings" v-model.number="localuser.fileLoading.maxConcurrentUpload" type="range" min="1" max="10"
            :placeholder="$t('general.number')" />
          <span class="range-value">{{ localuser.fileLoading.maxConcurrentUpload }}</span>
        </div>
      </div>
      <div class="settings-number-input item">
        <div class="no-padding">
          <label for="uploadChunkSizeMb">{{ $t("fileLoading.uploadChunkSizeMb") }}</label>
          <HelpTooltipIcon :text="$t('fileLoading.uploadChunkSizeMbHelp')" />
        </div>
        <div class="no-padding">
          <input id="uploadChunkSizeMb" class="sizeInput input" @change="updateSettings" v-model.number="localuser.fileLoading.uploadChunkSizeMb" type="number" min="0"
            :placeholder="$t('general.number')" />
        </div>
      </div>
      <div class="settings-number-input item">
        <div class="no-padding">
          <label for="downloadChunkSizeMb">{{ $t("fileLoading.downloadChunkSizeMb") }}</label>
          <HelpTooltipIcon :text="$t('fileLoading.downloadChunkSizeMbHelp')" />
        </div>
        <div class="no-padding">
          <input id="downloadChunkSizeMb" class="sizeInput input" @change="updateSettings" v-model.number="localuser.fileLoading.downloadChunkSizeMb" type="number" min="0"
            :placeholder="$t('general.number')" />
        </div>
      </div>
      <div class="settings-number-input item">
        <div class="no-padding">
          <label for="uploadStallTimeoutSeconds">{{ $t("fileLoading.uploadStallTimeoutSeconds") }}</label>
        </div>
        <div class="no-padding">
          <input id="uploadStallTimeoutSeconds" class="sizeInput input" @change="updateSettings" v-model.number="localuser.fileLoading.uploadStallTimeoutSeconds" type="number" min="1"
            :placeholder="$t('general.number')" />
        </div>
      </div>
      <ToggleSwitch class="item" v-model="localuser.fileLoading.clearAll" @change="updateSettings"
        :name="$t('fileLoading.clearAll')" />
      <ToggleSwitch class="item" v-model="localuser.fileLoading.preserveModTime" @change="updateSettings"
        :name="$t('fileLoading.preserveModTime')" />
    </div>
  </div>
</template>

<script>
import { notify } from "@/notify/index.ts";
import HelpTooltipIcon from "@/components/HelpTooltipIcon.vue";
import { state, mutations } from "@/store/index.ts";
import ToggleSwitch from "@/components/settings/ToggleSwitch.vue";

export default {
  name: "fileLoading",
  components: {
    HelpTooltipIcon,
    ToggleSwitch,
  },

  data() {
    return {
      localuser: {
        fileLoading: {
          clearAll: false,
          preserveModTime: false,
          maxConcurrentUpload: null,
          uploadChunkSizeMb: null,
          downloadChunkSizeMb: null,
          uploadStallTimeoutSeconds: null,
        },
      },
    };
  },
  computed: {
    user() {
      return state.user;
    },
    active() {
      return state.activeSettingsView === "fileLoading-main";
    },
  },
  mounted() {
    this.localuser = JSON.parse(JSON.stringify(state.user));
    if (!this.localuser.fileLoading) {
      this.localuser.fileLoading = {};
    }
    if (this.localuser.fileLoading.downloadChunkSizeMb === undefined || this.localuser.fileLoading.downloadChunkSizeMb === null) {
      this.localuser.fileLoading.downloadChunkSizeMb = 0;
    }
    if (!(this.localuser.fileLoading.uploadStallTimeoutSeconds > 0)) {
      this.localuser.fileLoading.uploadStallTimeoutSeconds = 10;
    }
  },
  methods: {
    async updateSettings() {
      const values = this.localuser.fileLoading;
      // An emptied or negative number falls back to its default
      const atLeast = (value, min, fallback) => (Number(value) >= min && value !== "" ? Number(value) : fallback);
      values.uploadChunkSizeMb = atLeast(values.uploadChunkSizeMb, 0, 10);
      values.downloadChunkSizeMb = atLeast(values.downloadChunkSizeMb, 0, 0);
      values.uploadStallTimeoutSeconds = atLeast(values.uploadStallTimeoutSeconds, 1, 10);
      try {
        await mutations.updateCurrentUser({ fileLoading: { ...values } });
        notify.showSuccessToast(this.$t("settings.settingsUpdated"));
      } catch (e) {
        console.error(e);
        notify.showError(e?.message || e);
      }
    },
  },
};
</script>

<style scoped>
.card-content h3 {
  text-align: center;
}

.settings-number-input {
  display: flex;
  align-items: center;
  justify-content: space-between;
  width: 100%;
  padding: 1em;
}

.settings-number-input div {
  display: flex;
  padding: 0.5em;
  align-items: center;
}

.range-value {
  margin-left: 1em;
  min-width: 2ch;
  text-align: center;
}

.item {
  padding: 1em;
}
</style>
