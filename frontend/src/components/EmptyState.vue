<template>
  <div class="empty-state">
    <i v-if="icon" class="material-symbols" aria-hidden="true">{{ icon }}</i>
    <slot>
      <p>{{ text }}</p>
    </slot>
  </div>
</template>

<script setup vapor lang="ts">
/** A panel or list without entries, with what to do or why. */
withDefaults(defineProps<{ icon?: string; text?: string }>(), { icon: "", text: "" });
defineSlots<{ default?(): unknown }>();
</script>
