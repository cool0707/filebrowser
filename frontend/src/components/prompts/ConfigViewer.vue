<template>
  <div class="card-content no-buttons prompt-panel">
    <div class="settings-items">
      <ToggleSwitch
        class="item"
        v-model="showFull"
        @update:model-value="fetchConfig"
        :name="t('settings.configViewerShowFull')"
      />
      <ToggleSwitch
        class="item"
        v-model="showComments"
        @update:model-value="fetchConfig"
        :name="t('settings.configViewerShowComments')"
      />
    </div>
    <div class="editor-container">
      <Editor
        :viewer-mode="true"
        :content="configContent"
        editor-mode="yaml"
        :read-only="true"
      />
    </div>
  </div>
</template>

<script setup vapor>
import { onMounted, ref } from "vue";
import { useI18n } from "@/i18n/index.ts";
import { createAsyncComponent } from "@/utils/asyncComponent.js";
import { config } from "@/api/settings.js";
import ToggleSwitch from "@/components/settings/ToggleSwitch.vue";

defineProps({
  promptId: {
    type: [String, Number],
    default: null,
  },
});

const Editor = createAsyncComponent(() => import('@/views/files/Editor.vue'));

const { t } = useI18n();

const showFull = ref(false);
const showComments = ref(false);
const configContent = ref("");
const latestConfigRequestId = ref(0);

async function fetchConfig() {
  const requestId = ++latestConfigRequestId.value;
  try {
    const response = await config(showFull.value, showComments.value);
    const text = await response.text();
    if (requestId !== latestConfigRequestId.value) {
      return;
    }
    configContent.value = text;
  } catch (e) {
    if (requestId !== latestConfigRequestId.value) {
      return;
    }
    console.error(e);
    const errorMessage =
      e && typeof e === "object" && "message" in e ? String(e.message) : "Unknown error";
    configContent.value = `Error loading config: ${errorMessage}`;
  }
}

onMounted(() => {
  void fetchConfig();
});
</script>
