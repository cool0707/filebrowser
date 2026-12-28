<template>
  <div class="card-content">
    <p>{{ $t("prompts.replaceMessage") }}</p>
  </div>

  <DialogActions :confirm-label="$t('general.replace')" danger @confirm="currentPrompt.confirm" />
</template>
<script>
import { getters, mutations } from "@/store/index.ts"; // Import your custom store
import DialogActions from "@/components/DialogActions.vue";

export default {
  name: "replace",
  components: { DialogActions },
  props: {
    promptId: {
      type: [String, Number],
      default: null,
    },
  },
  computed: {
    currentPrompt() {
      return getters.currentPrompt(); // Access the getter directly from the store
    },
  },
  methods: {
    closeTopPrompt() {
      mutations.closeTopPrompt();
    },
  },
};
</script>
