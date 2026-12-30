<template>
  <Teleport to="body">
    <div class="image-menu-backdrop" @pointerdown="onPress" @click="onClick" @contextmenu.prevent>
      <ul ref="menu" class="image-menu floating-window border-radius no-select" role="menu" :style="style">
        <li v-for="(item, index) in items" :key="item.id" role="none">
          <button type="button" class="action image-menu-item" role="menuitem" :data-action="item.id" :data-index="index">
            <i class="material-symbols">{{ item.icon }}</i>
            <span>{{ item.label }}</span>
          </button>
        </li>
      </ul>
    </div>
  </Teleport>
</template>

<script setup vapor lang="ts">
import { onBeforeUnmount, onMounted, ref, useTemplateRef } from "vue";

export interface ImageMenuItem {
  id: string;
  icon: string;
  label: string;
  run: () => void;
}

const props = defineProps<{
  items: ImageMenuItem[];
  /** Where it was asked for; the menu moves to stay on the screen */
  x: number;
  y: number;
}>();

const emit = defineEmits<{ close: [] }>();

defineOptions({ name: "ImageMenu" });

const MARGIN = 8;
const menu = useTemplateRef<HTMLElement>("menu");
const style = ref({ left: `${props.x}px`, top: `${props.y}px` });

/** One place for all clicks, as the finger that opened the menu causes one when it is lifted */
let pressed = false;

function onPress() {
  pressed = true;
}

function onClick(event: MouseEvent) {
  const target = event.target as Element;
  // The keyboard clicks without a press, with detail 0
  if (!pressed && event.detail > 0) return;
  const button = target.closest<HTMLElement>("[data-index]");
  if (!button && target.closest(".image-menu")) return;
  // First, as copying has to start within the click
  if (button) props.items[Number(button.dataset.index)]?.run();
  emit("close");
}

function onKeydown(event: KeyboardEvent) {
  if (event.key !== "Escape") return;
  event.preventDefault();
  event.stopImmediatePropagation();
  emit("close");
}

onMounted(() => {
  window.addEventListener("keydown", onKeydown, true);
  const el = menu.value;
  if (!el) return;
  const within = (value: number, size: number, space: number) =>
    `${Math.max(MARGIN, Math.min(value, space - size - MARGIN))}px`;
  style.value = {
    left: within(props.x, el.offsetWidth, window.innerWidth),
    top: within(props.y, el.offsetHeight, window.innerHeight),
  };
});

onBeforeUnmount(() => window.removeEventListener("keydown", onKeydown, true));
</script>

<style scoped>
.image-menu-backdrop {
  position: fixed;
  inset: 0;
  z-index: 10;
}

.image-menu {
  position: fixed;
  min-width: 11rem;
  margin: 0;
  padding: var(--space-1);
  list-style: none;
}

.image-menu-item {
  display: flex;
  align-items: center;
  justify-content: flex-start;
  gap: var(--space-3);
  width: 100%;
  min-height: 2.75rem;
  padding: 0 var(--space-3);
  font-size: var(--text-base);
}
</style>
