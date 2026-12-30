<template>
  <div class="card-content">
    <p>{{ help || t("prompts.clipboardPasteHelp") }}</p>
    <textarea
      v-model="text"
      ref="textbox"
      class="input clipboard-text"
      rows="6"
      :aria-label="t('general.paste')"
      @paste="onPaste"
    ></textarea>
  </div>

  <DialogActions :confirm-disabled="text.trim() === ''" @confirm="submitText" />
</template>

<script setup vapor lang="ts">
import { onMounted, ref, useTemplateRef } from "vue";
import { useI18n } from "@/i18n/index.ts";
import { getters, mutations } from "@/store/index.ts";
import { clipboardBlobsToFiles } from "@/utils/clipboardFiles.ts";
import DialogActions from "@/components/DialogActions.vue";

defineProps<{ promptId?: string | number | null; help?: string }>();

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
