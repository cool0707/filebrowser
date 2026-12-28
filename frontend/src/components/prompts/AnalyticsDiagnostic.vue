<template>
  <div class="card-content no-buttons prompt-panel">
    <div class="editor-container">
      <Editor
        :viewer-mode="true"
        :content="previewContent"
        editor-mode="json"
        :read-only="true"
      />
    </div>
  </div>
</template>

<script>
import { createAsyncComponent } from "@/utils/asyncComponent.js";
import { notify } from "@/notify/index.ts";
import { getAnalyticsPreview } from "@/api/settings.js";

export default {
  name: "AnalyticsDiagnostic",
  components: {
    Editor: createAsyncComponent(() => import('@/views/files/Editor.vue')),
  },
  props: {
    promptId: {
      type: [String, Number],
      default: null,
    },
  },
  data() {
    return {
      previewContent: "",
    };
  },
  mounted() {
    void this.loadPreview();
  },
  methods: {
    async loadPreview() {
      try {
        const preview = await getAnalyticsPreview();
        this.previewContent = JSON.stringify(preview, null, 2);
      } catch (e) {
        console.error(e);
        notify.showErrorToast(this.$t("settings.analyticsPreviewFailed"));
        this.previewContent = "";
      }
    },
  },
};
</script>
