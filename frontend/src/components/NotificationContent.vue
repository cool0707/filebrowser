<template>
  <div class="notification-content-wrapper">
    <div class="notification-header">
      <i v-if="notification.icon" class="material-symbols notification-icon">{{ notification.icon }}</i>
      <div class="notification-message">{{ notification.message }}</div>
    </div>
    <div v-if="notification.buttons?.length" class="notification-buttons">
      <button
        v-for="(button, index) in notification.buttons"
        :key="index"
        type="button"
        class="button button--outline"
        :class="button.className"
        :aria-label="button.label"
        :title="button.label"
        @click="emit('action', button)"
      >
        {{ button.label }}
      </button>
    </div>
  </div>
</template>

<script setup vapor lang="ts" generic="Button extends { label: string; className?: string }">
/** The text and buttons of a notification, both while it pops up and in the history. */
defineProps<{ notification: { message: string; icon?: string; buttons?: Button[] } }>();
const emit = defineEmits<{ action: [button: Button] }>();
</script>

<style>
.notification-content-wrapper {
  flex: 1;
  display: flex;
  flex-direction: column;
  min-width: 0;
}

.notification-header {
  display: flex;
  align-items: center;
  gap: var(--space-2);
}

.notification-message {
  color: var(--onColor);
  padding: var(--space-4);
  flex: 1;
  overflow-wrap: break-word;
}

.notification-icon {
  font-size: var(--symbol-lg);
  opacity: 0.9;
  flex-shrink: 0;
}

.notification-buttons {
  display: flex;
  gap: var(--space-2);
  flex-wrap: wrap;
  margin-top: var(--space-1);
}

/* White on the colored background */
.notification-buttons .button {
  background: transparent;
  color: var(--onColor) !important;
  border-color: color-mix(in srgb, var(--onColor) 30%, transparent);
}

.notification-buttons .button:hover {
  background: color-mix(in srgb, var(--onColor) 10%, transparent);
  border-color: color-mix(in srgb, var(--onColor) 50%, transparent);
}
</style>
