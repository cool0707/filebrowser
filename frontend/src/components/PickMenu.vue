<template>
  <button
    ref="trigger"
    type="button"
    class="pick-trigger no-select"
    aria-haspopup="menu"
    :aria-expanded="open"
    :aria-label="label"
    @click="toggle"
  >
    <slot></slot>
  </button>
  <Teleport to="body">
    <transition name="pick-fade">
      <div v-if="open" class="pick-scrim" @click.stop="open = false" @contextmenu.prevent="open = false">
        <div class="pick-menu" role="menu" :aria-label="label" :style="position" @click.stop>
          <p v-if="title" class="pick-title">{{ title }}</p>
          <template v-for="(group, groupIndex) in groups" :key="groupIndex">
            <hr v-if="groupIndex > 0" />
            <button
              v-for="item in group"
              :key="item.id"
              type="button"
              class="pick-item"
              :role="item.checked === undefined ? 'menuitem' : 'menuitemradio'"
              :aria-checked="item.checked"
              :data-id="item.id"
              :style="{ paddingLeft: `${1 + (item.level ?? 0) * 0.9}em` }"
              @click="pick(item)"
            >
              <i :class="item.icon ? 'material-symbols-outlined' : 'material-symbols'">{{ item.icon ?? (item.checked ? "check" : "") }}</i>
              <span>{{ item.label }}</span>
            </button>
          </template>
        </div>
      </div>
    </transition>
  </Teleport>
</template>

<script lang="ts">
export interface PickItem {
  id: string;
  label: string;
  /** Left out for items that do something instead of being a choice */
  checked?: boolean;
  /** Shown instead of the check mark */
  icon?: string;
  /** Depth in a tree */
  level?: number;
}
</script>

<script setup vapor lang="ts">
import { type CSSProperties, onBeforeUnmount, onMounted, ref, useTemplateRef, watch } from "vue";
import { state } from "@/store/index.ts";

const props = defineProps<{
  label: string;
  title?: string;
  /** The side of the button the menu lines up with */
  align?: "start" | "end";
  /** A line is drawn between the groups */
  groups: PickItem[][];
}>();
const emit = defineEmits<{ pick: [id: string] }>();

defineSlots<{ default(): unknown }>();

defineOptions({ name: "PickMenu" });

const trigger = useTemplateRef<HTMLElement>("trigger");
const open = ref(false);
const position = ref<CSSProperties>({});

function toggle() {
  const rect = trigger.value?.getBoundingClientRect();
  if (!open.value && rect) {
    const top = rect.bottom + 4;
    position.value = {
      top: `${top}px`,
      ...(props.align === "end"
        ? { right: `${Math.max(8, document.documentElement.clientWidth - rect.right)}px` }
        : { left: `${Math.max(8, rect.left)}px` }),
      maxHeight: `${window.innerHeight - top - 16}px`,
    };
  }
  open.value = !open.value;
}

function pick(item: PickItem) {
  open.value = false;
  emit("pick", item.id);
}

function onKeydown(event: KeyboardEvent) {
  if (event.key !== "Escape" || !open.value) return;
  event.stopPropagation();
  open.value = false;
  trigger.value?.focus();
}

function close() {
  open.value = false;
}

watch(() => state.route?.path, close);

onMounted(() => {
  document.addEventListener("keydown", onKeydown, true);
  window.addEventListener("resize", close);
});
onBeforeUnmount(() => {
  document.removeEventListener("keydown", onKeydown, true);
  window.removeEventListener("resize", close);
});
</script>

<style scoped>
.pick-trigger {
  display: flex;
  align-items: center;
  min-width: 0;
  padding: 0;
  border: none;
  background: none;
  color: inherit;
  font: inherit;
  text-align: start;
  cursor: pointer;
}

.pick-scrim {
  position: fixed;
  inset: 0;
  z-index: 1002;
}

.pick-menu {
  position: absolute;
  box-sizing: border-box;
  min-width: 13em;
  max-width: calc(100vw - 5em);
  padding: var(--space-2) 0;
  overflow-y: auto;
  overscroll-behavior: contain;
  border: 1px solid var(--divider);
  border-radius: var(--radius-lg);
  background: var(--background);
  color: var(--textPrimary);
  box-shadow: var(--shadow-md);
}

.pick-title {
  margin: 0;
  padding: var(--space-2) var(--space-4);
  font-size: var(--text-sm);
  opacity: 0.75;
}

.pick-menu hr {
  margin: var(--space-2) 0;
  border: none;
  border-top: 1px solid var(--divider);
}

.pick-item {
  display: flex;
  align-items: center;
  justify-content: flex-start;
  gap: var(--space-4);
  width: 100%;
  min-height: 3em;
  padding: var(--space-2) var(--space-4);
  border: none;
  background: none;
  color: inherit;
  font: inherit;
  text-align: start;
  cursor: pointer;
}

.pick-item[aria-checked="true"] {
  background: color-mix(in srgb, var(--primaryColor) 18%, transparent);
}

.pick-item i {
  flex: 0 0 1em;
  font-size: var(--symbol-lg);
}

.pick-item span {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.pick-fade-enter-active,
.pick-fade-leave-active {
  transition: opacity 0.12s ease;
}

.pick-fade-enter-from,
.pick-fade-leave-to {
  opacity: 0;
}
</style>
