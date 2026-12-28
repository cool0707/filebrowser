<template>
  <div class="card-content">
    <p class="small">{{ $t("settings.userDefaultsDescription") }}</p>
    <div class="settings-items">
      <SettingsButton
        v-for="item in items"
        :key="item.prompt"
        class="item"
        :name="item.title"
        @activate="open(item)"
      />
    </div>
  </div>
</template>

<script>
import { mutations } from "@/store/index.ts";
import SettingsButton from "@/components/settings/SettingsButton.vue";

export default {
  name: "defaultsSettings",
  components: { SettingsButton },
  computed: {
    items() {
      return [
        { prompt: "user-defaults", title: this.$t("settings.userDefaults") },
        { prompt: "sidebar-link-defaults", title: this.$t("sidebar.sidebarLinkDefaults") },
        { prompt: "tool-access-defaults", title: this.$t("tools.toolAccessDefaults") },
        { prompt: "share-defaults", title: this.$t("share.shareDefaults") },
      ];
    },
  },
  methods: {
    open({ prompt, title }) {
      mutations.showPrompt({ name: prompt, props: { title: `${this.$t("settings.defaults")}: ${title}` } });
    },
  },
};
</script>
