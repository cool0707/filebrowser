<template>
  <div class="card-content">
    <div class="settings-items">
      <div class="account-row item">
        <span>{{ t("general.username") }}</span>
        <strong>{{ user.username }}</strong>
      </div>
      <SettingsButton v-if="canEdit" class="item" :name="t('settings.accountSecurity')" @activate="openEditor" />
    </div>
  </div>
</template>

<script setup vapor>
import { computed } from "vue";
import { useI18n } from "@/i18n/index.ts";
import { state, mutations } from "@/store/index.ts";
import { globalVars } from "@/utils/constants.ts";
import SettingsButton from "@/components/settings/SettingsButton.vue";

const { t } = useI18n();

const user = computed(() => state.user);

/** Without a password or passkeys the login is managed elsewhere */
const canEdit = computed(() => user.value.loginMethod === "password" || !!globalVars.passkeyAvailable || !!user.value.permissions?.admin);

function openEditor() {
  mutations.showPrompt({ name: "user-edit", props: { targetUsername: user.value.username } });
}
</script>

<style scoped>
.account-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--space-4);
}
</style>
