<template>
  <ExpandDropdown
    :model-value="locale"
    :options="languageOptions"
    :aria-label="t('general.language')"
    :disabled="disabled"
    @update:model-value="emit('update:locale', $event)"
  />
</template>

<script setup vapor>
import { computed } from "vue";
import { useI18n } from "@/i18n/index.ts";
import { locales } from "@/i18n/locales.ts";
import ExpandDropdown from "@/components/settings/ExpandDropdown.vue";

defineProps({
  locale: {
    type: String,
    required: true,
  },
  disabled: {
    type: Boolean,
    default: false,
  },
});

const emit = defineEmits({
  "update:locale": (locale) => typeof locale === "string",
});

const { t } = useI18n();

const languageOptions = computed(() => Object.entries(locales).map(([id, { name }]) => ({
  value: id,
  label: name,
})));
</script>
