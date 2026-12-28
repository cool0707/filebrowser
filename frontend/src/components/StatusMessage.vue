<template>
  <h2 class="message" :class="{ delayed: loading }">
    <LoadingSpinner v-if="loading" size="medium" />
    <i v-else class="material-symbols-outlined" aria-hidden="true">{{ icon }}</i>
    <span>{{ text || (loading ? t("general.loading", { suffix: "..." }) : t("files.lonely")) }}</span>
  </h2>
</template>

<script setup vapor lang="ts">
import { useI18n } from "@/i18n/index.ts";
import LoadingSpinner from "@/components/LoadingSpinner.vue";

/** Fills a view that has nothing else to show: it loads, is empty or failed. */
withDefaults(defineProps<{ loading?: boolean; icon?: string; text?: string }>(), {
  loading: false,
  icon: "sentiment_dissatisfied",
  text: "",
});

const { t } = useI18n();
</script>
