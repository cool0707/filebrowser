<template>
  <EntityPickerButton
    kind="group"
    multiple
    :label="t('general.groups')"
    :description="description"
    :username="username"
    :disabled="disabled"
    :initial-selected="modelValue"
    @selected="update"
  />
</template>

<script setup vapor>
import { useI18n } from "@/i18n/index.ts";
import EntityPickerButton from "@/components/settings/EntityPickerButton.vue";

defineProps({
  modelValue: {
    type: Array,
    default: () => [],
  },
  /** The user whose group memberships are being edited. */
  username: {
    type: String,
    default: "",
  },
  /** Optional help tooltip next to the row label. */
  description: {
    type: String,
    default: "",
  },
  disabled: {
    type: Boolean,
    default: false,
  },
});

const emit = defineEmits({
  "update:modelValue": (names) => Array.isArray(names),
});

const { t } = useI18n();

function update(names) {
  emit("update:modelValue", names);
}
</script>
