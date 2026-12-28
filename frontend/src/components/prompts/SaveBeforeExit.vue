<template>
  <div class="card-content">
    <p>{{ t("prompts.saveBeforeExitMessage") }}</p>
  </div>

  <DialogActions
    :cancel-label="t('buttons.keepEditing')"
    @cancel="keepEditing"
    :confirm-label="t('buttons.saveAndExit')"
    @confirm="saveAndExit"
  >
    <button
      type="button"
      class="button button--outline button--red"
      @click="discardAndExit"
      :aria-label="t('buttons.discardAndExit')"
      :title="t('buttons.discardAndExit')">
      {{ t("buttons.discardAndExit") }}
    </button>
  </DialogActions>
</template>

<script setup vapor>
import { computed, onBeforeUnmount } from "vue";
import { useI18n } from "@/i18n/index.ts";
import { getters, mutations } from "@/store/index.ts";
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
  if (event.keyCode === 27 && getters.currentPromptName() === "SaveBeforeExit") {
    event.stopImmediatePropagation();
    keepEditing();
  }
}

function keepEditing() {
  if (currentPrompt.value?.cancel) {
    currentPrompt.value.cancel();
  }
  mutations.closeTopPrompt();
}

async function saveAndExit() {
  if (currentPrompt.value?.confirm) {
    try {
      await currentPrompt.value.confirm();
      // Only close prompt if save succeeded
      mutations.closeTopPrompt();
    } catch (error) {
      // If save fails, keep the prompt open so user can try again or choose another option
      console.error("Save failed:", error);
      // The error notification is already shown by the save handler
    }
  }
}

function discardAndExit() {
  if (currentPrompt.value?.discard) {
    currentPrompt.value.discard();
  }
  mutations.closeTopPrompt();
}

// Listen for ESC key to treat it as "Keep Editing"
window.addEventListener("keydown", escKeyHandler, true);

onBeforeUnmount(() => {
  window.removeEventListener("keydown", escKeyHandler, true);
});
</script>
