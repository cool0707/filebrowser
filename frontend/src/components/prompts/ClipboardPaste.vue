<template>
  <div class="card-content">
    <p>{{ t("prompts.clipboardPasteHelp") }}</p>
    <textarea
      v-model="text"
      ref="textbox"
      class="input clipboard-text"
      rows="6"
      :aria-label="t('general.paste')"
      @paste="onPaste"
    ></textarea>
  </div>

  <div class="card-actions">
    <button
      type="button"
      class="button button--flat button--grey"
      :aria-label="t('general.cancel')"
      :title="t('general.cancel')"
      @click="mutations.closeTopPrompt()"
    >
      {{ t("general.cancel") }}
    </button>
    <button
      type="button"
      class="button button--flat"
      :disabled="text.trim() === ''"
      :aria-label="t('general.save')"
      :title="t('general.save')"
      @click="submitText"
    >
      {{ t("general.save") }}
    </button>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref, useTemplateRef } from "vue";
import { useI18n } from "@/i18n/index.ts";
import { getters, mutations } from "@/store/index.ts";
import { clipboardBlobsToFiles } from "@/utils/clipboardFiles.ts";

defineProps<{ promptId?: string | number | null }>();

defineOptions({ name: "ClipboardPaste" });

const { t } = useI18n();
const text = ref("");
const textbox = useTemplateRef<HTMLTextAreaElement>("textbox");

onMounted(() => textbox.value?.focus());

function submit(blobs: Blob[]) {
  const confirm = getters.currentPrompt()?.confirm as ((files: File[]) => void) | undefined;
  const files = clipboardBlobsToFiles(blobs);
  mutations.closeTopPrompt(undefined, { skipCancel: true });
  confirm?.(files);
}

function submitText() {
  submit([new Blob([text.value], { type: "text/plain" })]);
}

/** An image cannot go in the text box, so it is saved right away. Text is left for the user to check. */
function onPaste(event: ClipboardEvent) {
  const data = event.clipboardData;
  if (data?.getData("text/plain").trim()) return;
  const images = Array.from(data?.files ?? []).filter((file) => file.type.startsWith("image/"));
  if (images.length === 0) return;
  event.preventDefault();
  submit(images);
}
</script>

<style scoped>
.clipboard-text {
  width: 100%;
  box-sizing: border-box;
  resize: vertical;
}
</style>
