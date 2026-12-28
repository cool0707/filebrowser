<template>
  <div class="card-content">
    <p>{{ $t("prompts.closeWithActiveUploadsMessage") }}</p>
  </div>

  <DialogActions
    :cancel-label="$t('general.stay')"
    @cancel="stayOnPrompt"
    :confirm-label="$t('buttons.closeAnyway')"
    danger
    @confirm="closeAnyway"
  />
</template>

<script>
import { getters } from "@/store/index.ts";
import DialogActions from "@/components/DialogActions.vue";

export default {
  name: "closeWithActiveUploads",
  components: { DialogActions },
  props: {
    promptId: {
      type: [String, Number],
      default: null,
    },
  },
  computed: {
    currentPrompt() {
      return getters.currentPrompt();
    },
  },
  created() {
    // Listen for ESC key to treat it as "Stay on Prompt"
    window.addEventListener("keydown", this.escKeyHandler, true);
  },
  beforeUnmount() {
    window.removeEventListener("keydown", this.escKeyHandler, true);
  },
  methods: {
    escKeyHandler(event) {
      if (event.keyCode === 27 && getters.currentPromptName() === "CloseWithActiveUploads") {
        event.stopImmediatePropagation();
        this.stayOnPrompt();
      }
    },
    stayOnPrompt() {
      if (this.currentPrompt?.cancel) {
        this.currentPrompt.cancel();
      }
      // Don't call closeTopHover here - the cancel callback handles it
    },
    closeAnyway() {
      if (this.currentPrompt?.confirm) {
        this.currentPrompt.confirm();
      }
      // Don't call closeTopHover here - the confirm callback handles it
    },
  },
};
</script>
