<template>
  <div class="card-content">
    <p>{{ $t("prompts.saveBeforeExitMessage") }}</p>
  </div>

  <DialogActions
    :cancel-label="$t('buttons.keepEditing')"
    @cancel="keepEditing"
    :confirm-label="$t('buttons.saveAndExit')"
    @confirm="saveAndExit"
  >
    <button
      type="button"
      class="button button--flat button--blue"
      @click="discardAndExit"
      :aria-label="$t('buttons.discardAndExit')"
      :title="$t('buttons.discardAndExit')">
      {{ $t("buttons.discardAndExit") }}
    </button>
  </DialogActions>
</template>

<script>
import { getters, mutations } from "@/store/index.ts";
import DialogActions from "@/components/DialogActions.vue";

export default {
  name: "saveBeforeExit",
  components: { DialogActions },
  computed: {
    currentPrompt() {
      return getters.currentPrompt();
    },
  },
  props: {
    promptId: {
      type: [String, Number],
      default: null,
    },
  },
  created() {
    // Listen for ESC key to treat it as "Keep Editing"
    window.addEventListener("keydown", this.escKeyHandler, true);
  },
  beforeUnmount() {
    window.removeEventListener("keydown", this.escKeyHandler, true);
  },
  methods: {
    escKeyHandler(event) {
      if (event.keyCode === 27 && getters.currentPromptName() === "SaveBeforeExit") {
        event.stopImmediatePropagation();
        this.keepEditing();
      }
    },
    keepEditing() {
      if (this.currentPrompt?.cancel) {
        this.currentPrompt.cancel();
      }
      mutations.closeTopPrompt();
    },
    async saveAndExit() {
      if (this.currentPrompt?.confirm) {
        try {
          await this.currentPrompt.confirm();
          // Only close prompt if save succeeded
          mutations.closeTopPrompt();
        } catch (error) {
          // If save fails, keep the prompt open so user can try again or choose another option
          console.error("Save failed:", error);
          // The error notification is already shown by the save handler
        }
      }
    },
    discardAndExit() {
      if (this.currentPrompt?.discard) {
        this.currentPrompt.discard();
      }
      mutations.closeTopPrompt();
    },
  },
};
</script>
