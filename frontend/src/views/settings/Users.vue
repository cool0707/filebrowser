<template>
  <FloatingActionButton
    v-if="isAdmin"
    icon="add"
    variant="primary"
    position="bottom-right"
    :edge-offset="{ bottom: '1rem', right: '1rem' }"
    :auto-hide="false"
    :label="newUserLabel()"
    @press="openPrompt(null)"
  />
  <Errors v-if="error" :errorCode="error.status" />

  <div class="card-content full has-fab-bottom-right">
    <div v-if="isAdmin" class="settings-items user-defaults-entry">
      <GuestModeSwitch v-if="!globalVars.noAuth" class="item" @changed="reloadUsers" />
      <ActivityViewerButton class="item" :href="activityViewerHref" />
    </div>
    <SettingsTable
      :columns="userTableColumns"
      :items="users"
      item-key="username"
      default-sort-key="username"
      :aria-label="t('general.users')"
      :loading="loading"
    >
      <template #cell-admin="{ row }">
        <i v-if="row.permissions.admin" class="material-symbols">done</i>
        <i v-else class="material-symbols">close</i>
      </template>
      <template #cell-scopes="{ row }">{{ formatScopes(row.scopes) }}</template>
      <template #cell-actions="{ row }">
        <div
          @click="openPrompt(row.username)"
          class="clickable action button"
          role="button"
          tabindex="0"
          :aria-label="t('general.edit')"
          :title="t('general.edit')"
          @keydown.enter.prevent="openPrompt(row.username)"
          @keydown.space.prevent="openPrompt(row.username)"
        >
          <i class="material-symbols">edit</i>
        </div>
      </template>
    </SettingsTable>
  </div>

</template>

<script setup vapor>
import { computed, onBeforeUnmount, onMounted, ref } from "vue";
import { useI18n } from "@/i18n/index.ts";
import { state, mutations } from "@/store/index.ts";
import { usersApi } from "@/api/index.js";
import Errors from "@/views/Errors.vue";
import SettingsTable from "@/components/settings/Table.vue";
import ActivityViewerButton from "@/components/settings/ActivityViewerButton.vue";
import GuestModeSwitch from "@/components/settings/GuestModeSwitch.vue";
import FloatingActionButton from "@/components/settings/FloatingActionButton.vue";
import { activityViewerPresets } from "@/utils/activityViewerLink.js";
import { eventBus } from "@/store/eventBus.ts";
import { globalVars } from "@/utils/constants.ts";

const { t } = useI18n();

const error = ref(null);
const users = ref([]);
/** Local fetch state; avoids global Settings overlay spinner (table shows its own). */
const loading = ref(true);
const isAdmin = computed(() => state.user.permissions.admin);

const userTableColumns = computed(() => [
  {
    key: "username",
    label: t("general.username"),
    sortable: true,
  },
  {
    key: "loginMethod",
    label: t("settings.loginMethod"),
    sortable: true,
  },
  {
    key: "admin",
    label: t("general.admin"),
  },
  {
    key: "scopes",
    label: t("general.scopes"),
  },
  {
    key: "actions",
    label: "",
    align: "right",
    narrow: true,
  },
]);

const activityViewerHref = computed(() => activityViewerPresets.users());

function newUserLabel() {
  return t("general.newUser");
}

async function reloadUsers() {
  loading.value = true;
  try {
    users.value = await usersApi.getAllUsers();
    error.value = null; // Clear any previous errors
  } catch (e) {
    error.value = e;
  } finally {
    loading.value = false;
  }
}

function formatScopes(scopes) {
  if (!Array.isArray(scopes)) {
    return scopes;
  }
  return scopes
    .map((scope) => `"${scope.name}": "${scope.scope}"`)
    .join(", ");
}

function openPrompt(targetUsername) {
  if (targetUsername) {
    mutations.showPrompt({ name: "user-edit", props: { targetUsername } });
  } else {
    mutations.showPrompt({ name: "user-edit" });
  }
}

void (async () => {
  await reloadUsers();
})();

onMounted(() => {
  // Listen for user changes
  eventBus.on('usersChanged', reloadUsers);
});

onBeforeUnmount(() => {
  // Clean up event listener
  eventBus.off('usersChanged', reloadUsers);
});
</script>

<style scoped>
.card-content.full :deep(.settings-table-wrapper) {
  margin-top: var(--space-3);
}
</style>
