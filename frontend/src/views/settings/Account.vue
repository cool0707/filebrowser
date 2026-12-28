<template>
  <div class="card-content">
    <div class="settings-items">
      <div class="account-row item">
        <span>{{ $t("general.username") }}</span>
        <strong>{{ user.username }}</strong>
      </div>
      <SettingsButton v-if="canEdit" class="item" :name="$t('settings.accountSecurity')" @activate="openEditor" />
    </div>
  </div>
</template>

<script>
import { state, mutations } from "@/store/index.ts";
import { globalVars } from "@/utils/constants.ts";
import SettingsButton from "@/components/settings/SettingsButton.vue";

export default {
  name: "accountSettings",
  components: { SettingsButton },
  computed: {
    user: () => state.user,
    /** Without a password or passkeys the login is managed elsewhere */
    canEdit() {
      return this.user.loginMethod === "password" || !!globalVars.passkeyAvailable || !!this.user.permissions?.admin;
    },
  },
  methods: {
    openEditor() {
      mutations.showPrompt({ name: "user-edit", props: { targetUsername: this.user.username } });
    },
  },
};
</script>

<style scoped>
.account-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--space-4);
}
</style>
