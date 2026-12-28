<template>
  <div class="error-message chunk-load-error">
    <StatusMessage icon="error" :text="t('errors.internal')" />
  </div>
</template>

<script setup vapor>
import { onMounted } from "vue";
import { useI18n } from "@/i18n/index.ts";
import { notify } from "@/notify/index.ts";
import StatusMessage from "@/components/StatusMessage.vue";

const props = defineProps({
  error: {
    type: Error,
    default: null,
  },
});

const { t } = useI18n();

onMounted(() => {
  console.error("[LoadFailed]", props.error);
  notify.showError(props.error?.message ?? t("prompts.error"));
});
</script>
