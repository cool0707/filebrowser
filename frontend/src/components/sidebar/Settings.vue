<template>
  <!-- Phones show the list as a page of its own -->
  <SettingsNav v-if="!isMobile" />
</template>

<script setup vapor>
import { computed } from "vue";
import { getters } from "@/store/index.ts";
import SettingsNav from "@/components/settings/SettingsNav.vue";

const isMobile = computed(() => getters.isMobile());
</script>
