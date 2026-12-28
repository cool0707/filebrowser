<template>
  <FloatingActionButton
    icon="close"
    icon-size="1em"
    size="small"
    position="top-center"
    :slide-in="slideIn"
    :offset="{ top: '6px' }"
    interactive-zone
    :auto-hide="false"
    :label="t('general.close', { suffix: '' })"
  />
</template>

<script setup vapor lang="ts">
import { useI18n } from "@/i18n/index.ts";
import FloatingActionButton from "@/components/settings/FloatingActionButton.vue";

/** Closes an office editor that fills the whole page. Listen to @press. */
defineProps<{ slideIn?: boolean }>();

const { t } = useI18n();
</script>
