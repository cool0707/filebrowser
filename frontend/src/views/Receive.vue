<template>
  <StatusMessage loading />
</template>

<script setup vapor lang="ts">
import { onMounted } from "vue";
import { useRoute } from "vue-router";
import StatusMessage from "@/components/StatusMessage.vue";
import { receiveSharedFiles } from "@/utils/shareTarget.ts";

/** Where the share target leads to. It only stays until the files are read. */
defineOptions({ name: "ReceiveFiles" });

const route = useRoute();

onMounted(() => {
  void receiveSharedFiles(String(route.query.id ?? ""));
});
</script>
