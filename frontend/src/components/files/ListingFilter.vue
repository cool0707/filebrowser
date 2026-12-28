<template>
  <button
    type="button"
    class="button button--outline list-filter-toggle"
    :disabled="disabled"
    @click="toggle"
    :aria-label="open ? t('general.cancel') : t('general.search')"
    :title="open ? t('general.cancel') : t('general.search')"
  >
    <i class="material-symbols">{{ open ? "close" : "search" }}</i>
  </button>
  <input
    v-if="open"
    ref="input"
    type="text"
    class="input filter-input"
    :value="modelValue"
    :placeholder="t('general.search')"
    :aria-label="t('general.search')"
    @input="emit('update:modelValue', $event.target.value)"
    @keydown.enter.prevent.stop
    @keydown.esc.prevent.stop="toggle"
  />
</template>

<script setup vapor>
import { nextTick, onBeforeUnmount, ref, useTemplateRef } from "vue";
import { useI18n } from "@/i18n/index.ts";

defineProps({
  modelValue: {
    type: String,
    default: "",
  },
  disabled: {
    type: Boolean,
    default: false,
  },
});

const emit = defineEmits({
  "update:modelValue": (value) => typeof value === "string",
});

const { t } = useI18n();
const inputRef = useTemplateRef("input");

const open = ref(false);

async function toggle() {
  open.value = !open.value;
  emit("update:modelValue", "");
  if (open.value) {
    await nextTick();
    inputRef.value?.focus();
  }
}

onBeforeUnmount(() => {
  emit("update:modelValue", "");
});
</script>

<style scoped>
.list-filter-toggle {
  margin-right: auto;
}

.filter-input {
  flex: 1 1 0;
  min-width: 0;
  min-height: 0;
  padding-block: 0;
}
</style>
