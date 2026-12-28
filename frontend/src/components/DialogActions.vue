<template>
  <div class="card-actions">
    <slot name="start" />
    <button
      v-if="!noCancel"
      type="button"
      class="button button--flat button--grey"
      :disabled="cancelDisabled"
      :aria-label="cancelLabel || t('general.cancel')"
      :title="cancelLabel || t('general.cancel')"
      @click="cancel"
    >
      {{ cancelLabel || t("general.cancel") }}
    </button>
    <slot />
    <button
      v-if="!noConfirm"
      type="button"
      class="button button--flat"
      :class="{ 'button--red': danger }"
      :disabled="confirmDisabled"
      :aria-label="confirmAriaLabel || confirmLabel || t('general.save')"
      :title="confirmLabel || t('general.save')"
      @click="emit('confirm', $event)"
    >
      {{ confirmLabel || t("general.save") }}
    </button>
  </div>
</template>

<script setup vapor lang="ts">
import { useI18n } from "@/i18n/index.ts";
import { mutations } from "@/store/index.ts";

/**
 * The bar at the bottom of a dialog: cancel first, the main action last.
 * More buttons go in the default slot, between the two. Without a @cancel
 * listener, cancel closes the dialog.
 */
const props = defineProps<{
  /** Defaults to "Save". */
  confirmLabel?: string;
  confirmAriaLabel?: string;
  confirmDisabled?: boolean;
  noConfirm?: boolean;
  /** Defaults to "Cancel". */
  cancelLabel?: string;
  cancelDisabled?: boolean;
  noCancel?: boolean;
  /** The main action deletes or replaces something. */
  danger?: boolean;
  onCancel?: (event: MouseEvent) => void;
}>();
const emit = defineEmits<{ confirm: [event: MouseEvent] }>();
defineSlots<{ start?(): unknown; default?(): unknown }>();

const { t } = useI18n();

function cancel(event: MouseEvent) {
  if (props.onCancel) {
    props.onCancel(event);
    return;
  }
  mutations.closeTopPrompt();
}
</script>
