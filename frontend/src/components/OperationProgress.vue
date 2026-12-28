<template>
  <div class="loading-content">
    <LoadingSpinner size="small" :mode="mode" />
    <p class="loading-text">{{ t("prompts.operationInProgress") }}</p>
  </div>
</template>

<script setup vapor lang="ts">
import { useI18n } from "@/i18n/index.ts";
import LoadingSpinner from "@/components/LoadingSpinner.vue";

/** Shown in a dialog while its operation runs. */
withDefaults(defineProps<{ mode?: string }>(), { mode: "spinner" });

const { t } = useI18n();
</script>
