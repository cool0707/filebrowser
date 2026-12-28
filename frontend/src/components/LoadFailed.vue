<template>
  <div class="error-message chunk-load-error">
    <StatusMessage icon="error" :text="$t('errors.internal')" />
  </div>
</template>

<script>
import { notify } from "@/notify/index.ts";
import StatusMessage from "@/components/StatusMessage.vue";

export default {
  name: "load-failed",
  components: { StatusMessage },
  props: {
    error: {
      type: Error,
      default: null,
    },
  },
  mounted() {
    console.error("[LoadFailed]", this.error);
    notify.showError(this.error?.message ?? this.$t("prompts.error"));
  },
};
</script>
