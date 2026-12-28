<template>
  <!-- Phones show the list as a page of its own -->
  <SettingsNav v-if="!isMobile" />
</template>

<script>
import { getters } from "@/store/index.ts";
import SettingsNav from "@/components/settings/SettingsNav.vue";

export default {
  name: "SidebarSettings",
  components: { SettingsNav },
  computed: {
    isMobile: () => getters.isMobile(),
  },
};
</script>
