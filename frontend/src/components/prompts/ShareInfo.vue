<template>
  <div class="card-content">
    <ShareDetails />
    <div class="share-link">
      <QrcodeVue class="qrcode" :value="link" :size="200" level="M" />
      <p>{{ link }}</p>
    </div>
  </div>
</template>

<script setup vapor lang="ts">
import QrcodeVue from "qrcode.vue";
import { computed } from "vue";
import ShareDetails from "@/components/files/ShareInfo.vue";
import { state } from "@/store/index.ts";

defineProps<{ promptId?: string | number }>();
defineOptions({ name: "ShareInfo" });

const link = computed(() => state.shareInfo.shareURL ?? "");
</script>

<style scoped>
.share-link {
  color: var(--textSecondary);
  font-size: var(--text-sm);
  text-align: center;
  word-break: break-all;
}

/* A code reader needs the white edge */
.qrcode {
  display: block;
  margin: var(--space-4) auto;
  border: 4px solid var(--onColor);
}
</style>
