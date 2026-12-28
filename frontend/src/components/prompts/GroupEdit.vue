<template>
  <div class="card-content">
    <p v-if="isNew">
      <label for="group-name">{{ t("access.groupName") }}</label>
      <input
        id="group-name"
        class="input"
        :class="{ 'form-invalid': nameError }"
        type="text"
        v-model="name"
        :placeholder="t('access.groupName')"
        v-focus
        @keyup.enter="submit"
      />
      <span v-if="nameError" class="name-error">{{ nameError }}</span>
    </p>
    <div v-else class="info-item">
      <strong>{{ t("access.groupName") }}</strong>
      <span aria-label="group name">{{ name }}</span>
    </div>
    <span class="members-label">{{ membersLabel }}</span>
    <EntityPickerList
      kind="user"
      multiple
      v-model="selected"
      :extra-options="selected"
    />
  </div>

  <DialogActions @cancel="closeTopPrompt" :confirm-disabled="!name || saving" @confirm="submit" />
</template>

<script setup vapor>
import { computed, ref } from "vue";
import { useI18n } from "@/i18n/index.ts";
import { accessApi } from "@/api/index.js";
import { mutations } from "@/store/index.ts";
import { notify } from "@/notify/index.ts";
import { eventBus } from "@/store/eventBus.ts";
import EntityPickerList from "./EntityPickerList.vue";
import { groupNameErrorText } from "@/utils/groups.js";
import DialogActions from "@/components/DialogActions.vue";

const props = defineProps({
  promptId: { type: [String, Number], default: null },
  group: { type: String, default: "" },
  members: { type: Array, default: () => [] },
  /** Existing group names used to block duplicate creation. */
  existingGroups: { type: Array, default: () => [] },
});

const { t } = useI18n();

const name = ref(props.group);
const selected = ref([...props.members]);
const saving = ref(false);

const membersLabel = computed(() => `${t("access.groupMembers")} (${selected.value.length})`);
const isNew = computed(() => !props.group);

/** Inline validation message for the name field (new groups only). */
const nameError = computed(() => {
  if (!isNew.value || !name.value) {
    return null;
  }
  const message = groupNameErrorText(name.value);
  if (message) {
    return message;
  }
  if (props.existingGroups.includes(name.value.trim())) {
    return t("access.groupExists");
  }
  return null;
});

function closeTopPrompt() {
  mutations.closeTopPrompt(props.promptId ?? undefined);
}

async function submit() {
  if (!name.value || nameError.value || saving.value) return;
  saving.value = true;
  try {
    await accessApi.saveGroup(name.value.trim(), selected.value, isNew.value);
    eventBus.emit("groupsChanged");
    mutations.closeTopPrompt(props.promptId ?? undefined);
  } catch (e) {
    notify.showError(e);
  } finally {
    saving.value = false;
  }
}
</script>

<style scoped>
.members-label {
  display: block;
  margin-bottom: var(--space-2);
}

.name-error {
  color: var(--dangerText);
  font-size: var(--text-sm);
}
</style>
