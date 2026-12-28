<template>
  <FloatingActionButton
    icon="add"
    variant="primary"
    position="bottom-right"
    :edge-offset="{ bottom: '1rem', right: '1rem' }"
    :auto-hide="false"
    :label="t('general.new')"
    @press="createPrompt"
  />
  <Errors v-if="error" :errorCode="error.status" />

  <div class="card-content full has-fab-bottom-right">
    <div class="settings-items">
      <ActivityViewerButton class="item" :href="activityViewerHref" />
    </div>
    <template v-if="links.length > 0">
      <p>
        {{ t("api.description") }}
        <a class="link" href="swagger/index.html">{{ t("api.swaggerLinkText") }}</a>
      </p>
    </template>
    <SettingsTable
      :columns="apiTableColumns"
      :items="links"
      item-key="name"
      default-sort-key="name"
      :aria-label="t('api.title')"
      :loading="loading"
    >
        <template #cell-name="{ row }">
          {{ row.name }}
          <strong v-if="row.revoked">({{ t("api.revoked") }})</strong>
        </template>
        <template #cell-issuedAt="{ row }">{{ formatTime(row.issuedAt) }}</template>
        <template #cell-expiresAt="{ row }">{{ formatTime(row.expiresAt) }}</template>
        <template #cell-permissions="{ row }">
          <template v-if="permissionsForRow(row)">
            <span
              v-for="(value, permission) in permissionsForRow(row)"
              :key="permission"
              :title="`${permission}: ${value ? t('general.enabled') : t('general.disabled')}`"
              class="clickable"
              @click.prevent="infoPrompt(row.name, row)"
            >
              {{ showResult(value) }}
            </span>
          </template>
          <span v-else>-</span>
        </template>
        <template #cell-actions="{ row }">
          <div class="api-table-actions">
            <button
              type="button"
              class="action"
              @click.prevent="infoPrompt(row.name, row)"
              :aria-label="t('general.actions')"
              :title="t('general.actions')"
            >
              <i class="material-symbols">info</i>
            </button>
            <button
              type="button"
              class="action"
              @click.stop="copyToClipboard(row.token)"
              :aria-label="t('buttons.copyToClipboard')"
              :title="t('buttons.copyToClipboard')"
            >
              <i class="material-symbols">content_paste</i>
            </button>
          </div>
        </template>
    </SettingsTable>
  </div>

</template>

<script setup vapor>
import { computed, onBeforeUnmount, onMounted, ref } from "vue";
import { useI18n } from "@/i18n/index.ts";
import { authApi } from "@/api/index.js";
import { state, mutations, getters } from "@/store/index.ts";
import { copyToClipboard as copyToClipboardUtil } from "@/utils/clipboard.js";
import Errors from "@/views/Errors.vue";
import SettingsTable from "@/components/settings/Table.vue";
import ActivityViewerButton from "@/components/settings/ActivityViewerButton.vue";
import FloatingActionButton from "@/components/settings/FloatingActionButton.vue";
import { activityViewerPresets } from "@/utils/activityViewerLink.js";
import { eventBus } from "@/store/eventBus.ts";

const { t } = useI18n();

const error = ref(null);
const links = ref([]);
/** Local fetch state; avoids global Settings overlay spinner (table shows its own). */
const loading = ref(true);

const apiTableColumns = computed(() => [
  { key: "name", label: t("general.name"), sortable: true },
  {
    key: "issuedAt",
    label: t("general.created"),
    sortable: true,
    sortFn: (a, b) =>
      ((a?.issuedAt ?? 0) - (b?.issuedAt ?? 0)),
  },
  {
    key: "expiresAt",
    label: t("general.expires"),
    sortable: true,
    sortFn: (a, b) =>
      ((a?.expiresAt ?? 0) - (b?.expiresAt ?? 0)),
  },
  { key: "permissions", label: t("general.permissions") },
  {
    key: "actions",
    label: t("general.actions"),
    align: "right",
    narrow: true,
  },
]);

const activityViewerHref = computed(() => activityViewerPresets.apiTokens());

async function copyToClipboard(text) {
  await copyToClipboardUtil(text);
}

async function reloadApiKeys() {
  loading.value = true;
  try {
    // Fetch the API keys from the specified endpoint
    links.value = await authApi.getApiKeys();
    error.value = null; // Clear errors
  } catch (e) {
    // ignore 404 errors
    if (e.status !== 404) {
      error.value = e;
    }
  } finally {
    loading.value = false;
  }
}

function showResult(value) {
  return value ? "✓" : "✗";
}

function permissionsForRow(row) {
  if (row?.Permissions && Object.keys(row.Permissions).length > 0) {
    return row.Permissions;
  }
  if (row?.minimal && state.user?.permissions) {
    return getters.apiTokenPermissionCaps();
  }
  return null;
}

function createPrompt() {
  mutations.showPrompt({
    name: "CreateApi",
    props: {
      permissions: getters.apiTokenPermissionCaps(),
      userPermissions: getters.apiTokenPermissionCaps(),
    },
  });
}

function infoPrompt(name, info) {
  mutations.showPrompt({ name: "ActionApi", props: { name: name, info: info } });
}

function formatTime(time) {
  return new Date(time * 1000).toLocaleDateString("en-US", {
    year: "numeric",
    month: "long",
    day: "numeric",
  });
}

void (async () => {
  await reloadApiKeys();
})();

onMounted(() => {
  // Listen for API key changes
  eventBus.on('apiKeysChanged', reloadApiKeys);
});

onBeforeUnmount(() => {
  // Clean up event listener
  eventBus.off('apiKeysChanged', reloadApiKeys);
});
</script>
<style>
.api-table-actions {
  display: inline-flex;
  flex-flow: row nowrap;
  gap: var(--space-1);
  justify-content: flex-end;
  align-items: center;
}

.api-table-actions .action {
  flex-shrink: 0;
}
</style>
<style scoped>
.card-content.full :deep(.settings-table-wrapper) {
  margin-top: var(--space-3);
}
</style>
