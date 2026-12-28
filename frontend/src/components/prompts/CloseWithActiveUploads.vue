<template>
  <div class="card-content">
    <p>{{ t("prompts.closeWithActiveUploadsMessage") }}</p>
  </div>

  <DialogActions
    :cancel-label="t('general.stay')"
    @cancel="stayOnPrompt"
    :confirm-label="t('buttons.closeAnyway')"
    danger
    @confirm="closeAnyway"
  />
</template>

<script setup vapor>
import { computed, onBeforeUnmount } from "vue";
import { useI18n } from "@/i18n/index.ts";
import { getters } from "@/store/index.ts";
import DialogActions from "@/components/DialogActions.vue";

defineProps({
  promptId: {
    type: [String, Number],
    default: null,
  },
});

const { t } = useI18n();

const currentPrompt = computed(() => getters.currentPrompt());

function escKeyHandler(event) {
  if (event.keyCode === 27 && getters.currentPromptName() === "CloseWithActiveUploads") {
    event.stopImmediatePropagation();
    stayOnPrompt();
  }
}

function stayOnPrompt() {
  if (currentPrompt.value?.cancel) {
    currentPrompt.value.cancel();
  }
  // Don't call closeTopHover here - the cancel callback handles it
}

function closeAnyway() {
  if (currentPrompt.value?.confirm) {
    currentPrompt.value.confirm();
  }
  // Don't call closeTopHover here - the confirm callback handles it
}

// Listen for ESC key to treat it as "Stay on Prompt"
window.addEventListener("keydown", escKeyHandler, true);

onBeforeUnmount(() => {
  window.removeEventListener("keydown", escKeyHandler, true);
});
</script>
