<template>
  <div class="card-content">
    <OperationProgress v-show="busy" />
    <div v-show="!busy">
      <p>{{ message }}</p>
      <div class="filename-inputs">
        <slot />
      </div>
    </div>
  </div>
  <DialogActions :confirm-label="t('general.create')" :confirm-disabled="busy" @confirm="emit('create', $event)" />
</template>

<script setup vapor lang="ts">
import { useI18n } from "@/i18n/index.ts";
import DialogActions from "@/components/DialogActions.vue";
import OperationProgress from "@/components/OperationProgress.vue";

/** What the dialogs for a new file and a new folder look like. The icon and name fields go in the slot. */
defineProps<{ message: string; busy: boolean }>();
const emit = defineEmits<{ create: [event: Event] }>();
defineSlots<{ default?(): unknown }>();

const { t } = useI18n();
</script>
