<template>
  <div class="card-content">
    <template v-if="allowSkip">
      <p>{{ t("prompts.uploadConflictMessage") }}</p>
      <p>
        <strong>{{ t("prompts.optionLabel", { name: t("prompts.uploadMissing") }) }}</strong>
        {{ t("prompts.uploadMissingInfo") }}
      </p>
      <p v-if="canReplace">
        <strong>{{ t("prompts.optionLabel", { name: t("general.replace") }) }}</strong>
        {{ t("prompts.uploadReplaceInfo") }}
      </p>
      <p v-if="allowRename">
        <strong>{{ t("prompts.optionLabel", { name: t("general.rename") }) }}</strong>
        {{ t("prompts.uploadRenameInfo") }}
      </p>
    </template>
    <p v-else>{{ t("prompts.replaceMessage") }}</p>
  </div>
  <div class="card-actions">
    <button
      v-if="allowRename"
      type="button"
      class="button button--flat button--blue"
      :id="canReplace ? undefined : 'focus-prompt'"
      :disabled="submitting"
      @click="(event) => confirmAction(event, 'rename')"
      :aria-label="t('general.rename')"
      :title="t('general.rename')"
    >
      {{ t("general.rename") }}
    </button>
    <button
      v-if="allowSkip"
      type="button"
      class="button button--flat button--blue"
      :disabled="submitting"
      @click="(event) => confirmAction(event, 'skip')"
      :aria-label="t('prompts.uploadMissing')"
      :title="t('prompts.uploadMissing')"
    >
      {{ t("prompts.uploadMissing") }}
    </button>
    <button
      v-if="canReplace"
      type="button"
      id="focus-prompt"
      class="button button--flat button--red"
      :disabled="isSameFile || submitting"
      @click="(event) => confirmAction(event, 'overwrite')"
      :aria-label="t('general.replace')"
      :title="t('general.replace')">
      {{ t("general.replace") }}
    </button>
  </div>
</template>

<script setup vapor>
import { computed, ref } from "vue";
import { useI18n } from "@/i18n/index.ts";
import { getters, state } from "@/store/index.ts";

defineProps({
  promptId: {
    type: [String, Number],
    default: null,
  },
});

const { t } = useI18n();

const submitting = ref(false);

const currentPrompt = computed(() => getters.currentPrompt());
const allowRename = computed(() => currentPrompt.value.props?.allowRename !== false);
const allowSkip = computed(() => currentPrompt.value.props?.allowSkip === true);
const isSameFile = computed(() => currentPrompt.value.props?.isSameFile === true);

const canReplace = computed(() => {
  // Replacing changes the destination, which for copy/move is not the source being browsed
  const canModify = !!getters.sourcePermissions(currentPrompt.value.props?.destSource).modify;
  if (getters.isShare()) {
    return canModify && !!state.shareInfo?.allowReplacements;
  }
  return canModify;
});

async function confirmAction(event, action) {
  if (submitting.value) return;
  submitting.value = true;
  try {
    await currentPrompt.value.confirm(event, action);
  } finally {
    submitting.value = false;
  }
}
</script>
