<template>
  <CreateItemDialog :message="t('files.newFolderMessage')" :busy="creating" @create="submit">
    <i class="primary-icons material-symbols-outlined file-type-icon" aria-hidden="true">folder</i>
    <input v-model.trim="name" v-focus aria-label="New Folder Name" class="input" type="text" @keyup.enter="submit" />
  </CreateItemDialog>
</template>

<script setup vapor lang="ts">
import { useI18n } from "@/i18n/index.ts";
import CreateItemDialog from "@/components/prompts/CreateItemDialog.vue";
import { useCreateItem, type CreateBase } from "@/composables/useCreateItem.ts";

const props = withDefaults(defineProps<{ promptId?: string | number; base?: CreateBase }>(), {
  promptId: undefined,
  base: null,
});
defineOptions({ name: "new-dir" });

const { t } = useI18n();

const { name, creating, submit } = useCreateItem({ prompt: "new-dir", base: () => props.base });
defineExpose({ name, creating, submit });
</script>
