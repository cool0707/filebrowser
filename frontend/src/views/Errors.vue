<template>
  <div class="error-message">
    <StatusMessage :icon="info.icon" :text="errorMessage" />
  </div>
</template>

<script>
const errors = {
  0: { icon: "cloud_off" },
  401: { icon: "error" },
  403: { icon: "error" },
  404: { icon: "gps_off" },
  share404: { icon: "gps_off" },
  500: { icon: "error_outline" },
};
</script>

<script setup vapor>
import { computed } from "vue";
import { useI18n } from "@/i18n/index.ts";
import StatusMessage from "@/components/StatusMessage.vue";

const props = defineProps({
  errorCode: [Number, String],
  showHeader: Boolean,
});

const { t } = useI18n();

const info = computed(() => errors[props.errorCode] || errors[500]);

const errorMessage = computed(() => {
  switch (props.errorCode) {
    case 0:
      return t('errors.connection');
    case 401:
    case 403:
      return t('errors.forbidden');
    case 404:
      return t('errors.notFound');
    case 'share404':
      return t('errors.shareNotFound');
    default:
      return t('errors.internal');
  }
});
</script>
