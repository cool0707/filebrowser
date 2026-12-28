<template>
  <FloatingActionButton
    icon="add"
    variant="primary"
    position="bottom-right"
    :edge-offset="{ bottom: '1rem', right: '1rem' }"
    :auto-hide="false"
    :label="t('access.newGroup')"
    @press="openPrompt(null)"
  />
  <Errors v-if="error" :errorCode="error.status" />

  <div class="card-content full has-fab-bottom-right">
    <p v-if="globalVars.oidcAvailable" class="note">{{ t("access.groupsOidcNote") }}</p>
    <SettingsTable
      :columns="columns"
      :items="rows"
      item-key="name"
      default-sort-key="name"
      :aria-label="t('general.groups')"
      :loading="loading"
    >
      <template #cell-members="{ row }">{{ row.members.join(", ") }}</template>
      <template #cell-actions="{ row }">
        <div class="row-actions">
          <button
            type="button"
            class="action"
            :aria-label="t('general.edit')"
            :title="t('general.edit')"
            @click="openPrompt(row.name)"
          >
            <i class="material-symbols">edit</i>
          </button>
          <button
            type="button"
            class="action"
            :aria-label="t('general.delete')"
            :title="t('general.delete')"
            @click="remove(row.name)"
          >
            <i class="material-symbols">delete</i>
          </button>
        </div>
      </template>
    </SettingsTable>
  </div>
</template>

<script setup vapor>
import { computed, onBeforeUnmount, onMounted, ref } from "vue";
import { useI18n } from "@/i18n/index.ts";
import { mutations } from "@/store/index.ts";
import { accessApi } from "@/api/index.js";
import { notify } from "@/notify/index.ts";
import Errors from "@/views/Errors.vue";
import SettingsTable from "@/components/settings/Table.vue";
import FloatingActionButton from "@/components/settings/FloatingActionButton.vue";
import { eventBus } from "@/store/eventBus.ts";
import { globalVars } from "@/utils/constants.ts";

const { t } = useI18n();

const error = ref(null);
const groups = ref([]);
const members = ref(new Map());
const loading = ref(true);

const rows = computed(() => groups.value.map((name) => {
  const localMembers = members.value.get(name) || [];
  return { name, members: localMembers, memberCount: localMembers.length };
}));

const columns = computed(() => {
  return [
    { key: "name", label: t("access.groupName"), sortable: true },
    {
      key: "memberCount",
      label: t("access.groupMembers"),
      sortable: true,
      // Compare numerically; the default comparator sorts as strings ("10" < "9").
      sortFn: (a, b) => a.memberCount - b.memberCount,
    },
    { key: "members", label: t("general.users", { suffix: "" }) },
    { key: "actions", label: t("general.edit"), align: "right", narrow: true },
  ];
});

async function reload() {
  loading.value = true;
  try {
    const res = await accessApi.getGroupsWithMembers();
    groups.value = res.groups || [];
    members.value = new Map(Object.entries(res.members || {}));
    error.value = null;
  } catch (e) {
    error.value = e;
  } finally {
    loading.value = false;
  }
}

function openPrompt(group) {
  mutations.showPrompt({
    name: "group-edit",
    props: {
      title: group ? t("access.editGroup") : t("access.newGroup"),
      existingGroups: groups.value,
      ...(group ? { group, members: members.value.get(group) || [] } : {}),
    },
  });
}

function remove(group) {
  mutations.showPrompt({
    name: "generic",
    props: {
      title: t("general.delete"),
      body: t("access.deleteGroupConfirm", { name: group }),
      buttons: [
        {
          label: t("general.cancel"),
          className: "button--grey",
          action: () => mutations.closeTopPrompt(),
        },
        {
          label: t("general.delete"),
          className: "button--red",
          action: async () => {
            try {
              await accessApi.deleteGroup(group);
              eventBus.emit("groupsChanged");
            } catch (e) {
              notify.showError(e);
            } finally {
              mutations.closeTopPrompt();
            }
          },
        },
      ],
    },
  });
}

void (async () => {
  await reload();
})();

onMounted(() => {
  eventBus.on("groupsChanged", reload);
});

onBeforeUnmount(() => {
  eventBus.off("groupsChanged", reload);
});
</script>

<style scoped>
.card-content.full :deep(.settings-table-wrapper) {
  margin-top: var(--space-3);
}

.row-actions {
  display: flex;
  justify-content: flex-end;
  gap: var(--space-1);
}

.note {
  opacity: 0.75;
  margin: var(--space-2) var(--space-4) 0;
}
</style>
