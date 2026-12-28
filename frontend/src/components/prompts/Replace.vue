<template>
  <div class="card-content">
    <p>{{ t("prompts.replaceMessage") }}</p>
  </div>

  <DialogActions :confirm-label="t('general.replace')" danger @confirm="currentPrompt.confirm" />
</template>
<script setup vapor>
import { computed } from "vue";
import { useI18n } from "@/i18n/index.ts";
import { getters } from "@/store/index.ts"; // Import your custom store
import DialogActions from "@/components/DialogActions.vue";

defineProps({
  promptId: {
    type: [String, Number],
    default: null,
  },
});

const { t } = useI18n();

const currentPrompt = computed(() => getters.currentPrompt());
</script>
