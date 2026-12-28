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

<script setup vapor>
import { onMounted, ref } from "vue";
import { useI18n } from "@/i18n/index.ts";
import { createAsyncComponent } from "@/utils/asyncComponent.js";
import { notify } from "@/notify/index.ts";
import { getAnalyticsPreview } from "@/api/settings.js";

defineProps({
  promptId: {
    type: [String, Number],
    default: null,
  },
});

const Editor = createAsyncComponent(() => import('@/views/files/Editor.vue'));

const { t } = useI18n();

const previewContent = ref("");

async function loadPreview() {
  try {
    const preview = await getAnalyticsPreview();
    previewContent.value = JSON.stringify(preview, null, 2);
  } catch (e) {
    console.error(e);
    notify.showErrorToast(t("settings.analyticsPreviewFailed"));
    previewContent.value = "";
  }
}

onMounted(() => {
  void loadPreview();
});
</script>
