<template>
  <div class="settings-items source-file-permissions">
    <ToggleSwitch
      class="item"
      :modelValue="permissions.view"
      @update:model-value="(v) => setPermission('view', v)"
      :enforceable="enforceable"
      :enforced="!!enforcedPermissions.view"
      @update:enforced="(v) => emit('enforced-change', { field: 'view', value: v })"
      :disabled="isValueDisabled('view')"
      :value-tooltip="configLockTooltip('view')"
      :name="viewPermissionName"
    />
    <ToggleSwitch
      class="item"
      :modelValue="permissions.download"
      @update:model-value="(v) => setPermission('download', v)"
      :enforceable="enforceable"
      :enforced="!!enforcedPermissions.download"
      @update:enforced="(v) => emit('enforced-change', { field: 'download', value: v })"
      :disabled="isValueDisabled('download')"
      :value-tooltip="configLockTooltip('download')"
      :name="downloadPermissionName"
    />
    <ToggleSwitch
      class="item"
      :modelValue="permissions.modify"
      @update:model-value="(v) => setPermission('modify', v)"
      :enforceable="enforceable"
      :enforced="!!enforcedPermissions.modify"
      @update:enforced="(v) => emit('enforced-change', { field: 'modify', value: v })"
      :disabled="isValueDisabled('modify')"
      :value-tooltip="configLockTooltip('modify')"
      :name="modifyPermissionName"
    />
    <ToggleSwitch
      class="item"
      :modelValue="permissions.create"
      @update:model-value="(v) => setPermission('create', v)"
      :enforceable="enforceable"
      :enforced="!!enforcedPermissions.create"
      @update:enforced="(v) => emit('enforced-change', { field: 'create', value: v })"
      :disabled="isValueDisabled('create')"
      :value-tooltip="configLockTooltip('create')"
      :name="createPermissionName"
    />
    <ToggleSwitch
      class="item"
      :modelValue="permissions.delete"
      @update:model-value="(v) => setPermission('delete', v)"
      :enforceable="enforceable"
      :enforced="!!enforcedPermissions.delete"
      @update:enforced="(v) => emit('enforced-change', { field: 'delete', value: v })"
      :disabled="isValueDisabled('delete')"
      :value-tooltip="configLockTooltip('delete')"
      :name="deletePermissionName"
    />
  </div>
</template>

<script setup vapor>
import { computed, nextTick, onMounted, ref } from "vue";
import { useI18n } from "@/i18n/index.ts";
import ToggleSwitch from "@/components/settings/ToggleSwitch.vue";

const props = defineProps({
  permissions: {
    type: Object,
    required: true,
  },
  enforceable: {
    type: Boolean,
    default: false,
  },
  enforcedPermissions: {
    type: Object,
    default: () => ({}),
  },
  configLockedPaths: {
    type: Array,
    default: () => [],
  },
});

const emit = defineEmits({
  changed: (change) => typeof change?.key === "string",
  "enforced-change": (change) => typeof change?.field === "string",
});

const { t } = useI18n();

const emitChanges = ref(false);

const viewPermissionName = computed(() => t("general.viewFiles"));
const downloadPermissionName = computed(() => t("general.downloadFiles"));
const modifyPermissionName = computed(() => t("general.editFiles"));
const createPermissionName = computed(() => t("general.createFiles"));
const deletePermissionName = computed(() => t("general.deleteFiles"));

function isConfigLocked(flag) {
  return props.configLockedPaths.includes(`defaultPermissions.${flag}`);
}

function isEnforced(flag) {
  switch (flag) {
    case "view":
      return !!props.enforcedPermissions.view;
    case "download":
      return !!props.enforcedPermissions.download;
    case "modify":
      return !!props.enforcedPermissions.modify;
    case "create":
      return !!props.enforcedPermissions.create;
    case "delete":
      return !!props.enforcedPermissions.delete;
    default:
      return false;
  }
}

function isValueDisabled(flag) {
  return isEnforced(flag) || isConfigLocked(flag);
}

function configLockTooltip(flag) {
  if (isConfigLocked(flag)) {
    return t("settings.lockedFromConfig");
  }
  return "";
}

function setPermission(key, value) {
  const current = permissionValue(key);
  if (current === undefined || current === value) {
    return;
  }
  if (emitChanges.value) {
    emit("changed", { key, value });
  }
}

function permissionValue(key) {
  switch (key) {
    case "view":
      return props.permissions.view;
    case "download":
      return props.permissions.download;
    case "modify":
      return props.permissions.modify;
    case "create":
      return props.permissions.create;
    case "delete":
      return props.permissions.delete;
    default:
      return undefined;
  }
}

onMounted(async () => {
  await nextTick();
  emitChanges.value = true;
});
</script>

<style scoped>
.source-file-permissions {
  margin-top: var(--space-2);
  padding-left: var(--space-2);
}
</style>
