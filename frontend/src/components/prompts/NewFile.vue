<template>
  <CreateItemDialog :message="t('prompts.newFileMessage')" :busy="creating" @create="submit">
    <i class="file-type-icon" :class="typeInfo.classes" aria-hidden="true">{{ typeInfo.materialSymbol }}</i>
    <template v-if="extension !== null">
      <input
        ref="stemInput"
        v-model.trim="stem"
        v-focus
        class="input"
        aria-label="FileName Field"
        type="text"
        @keyup.enter="submit"
      />
      <span class="extension-separator">.</span>
      <input
        v-model.trim="extension"
        class="input extension-input"
        type="text"
        :aria-label="t('prompts.newFileMessage')"
        @keyup.enter="submit"
      />
    </template>
    <input
      v-else
      ref="stemInput"
      v-model.trim="name"
      v-focus
      class="input"
      aria-label="FileName Field"
      type="text"
      @keyup.enter="submit"
    />
  </CreateItemDialog>
</template>

<script setup vapor lang="ts">
import { useI18n } from "@/i18n/index.ts";
import { computed, nextTick, onMounted, ref, useTemplateRef, watch } from "vue";
import CreateItemDialog from "@/components/prompts/CreateItemDialog.vue";
import { useCreateItem, type CreateBase } from "@/composables/useCreateItem.ts";
import { getFileExtension } from "@/utils/files.js";
import { getTypeInfoFromExt } from "@/utils/mimetype.js";

const props = withDefaults(
  defineProps<{
    promptId?: string | number;
    base?: CreateBase;
    /** Name to start with, e.g. from a template. Its extension gets a field of its own. */
    initialName?: string;
  }>(),
  { promptId: undefined, base: null, initialName: "" },
);
defineOptions({ name: "new-file" });

const { t } = useI18n();

const { name, creating, submit } = useCreateItem({
  prompt: "new-file",
  base: () => props.base,
  initialName: props.initialName.trim(),
});
const typeInfo = computed(() => getTypeInfoFromExt(name.value));

const suffix = getFileExtension(name.value);
const stem = ref(name.value.slice(0, name.value.length - suffix.length));
/** Without the dot. Null when the whole name is in one field. */
const extension = ref(suffix ? suffix.replace(/^\./, "") : null);
watch([stem, extension], () => {
  name.value = extension.value ? `${stem.value}.${extension.value}` : stem.value;
});

const stemInput = useTemplateRef<HTMLInputElement>("stemInput");
onMounted(async () => {
  if (!props.initialName) return;
  await nextTick();
  stemInput.value?.select();
});

defineExpose({ name, creating, submit });
</script>
