<template>
  <div class="memo-content" :class="{ editable }" @click="onClick">
    <template v-for="block in blocks" :key="block.key">
      <img v-if="block.image !== null" class="memo-picture" :src="imageUrl(block.image)" alt="" @load="onImageLoad(block.image)" @click.stop="emit('image', block.image)" />
      <textarea
        v-else-if="block.active"
        :ref="setInput"
        class="memo-part"
        rows="1"
        :placeholder="blocks.length === 1 ? placeholder : ''"
        :aria-label="label"
        :maxlength="maxLength"
        @input="onInput"
        @blur="onBlur"
        @keydown.stop="onKeydown"
        @paste="emit('pasted', $event)"
      ></textarea>
      <div v-else-if="block.source === ''" class="memo-empty" :data-start="block.start">{{ blocks.length === 1 && editable ? placeholder : "" }}</div>
      <!-- biome-ignore lint/nursery/noVueVHtml: renderMemo sanitizes -->
      <div v-else class="memo-text" :data-start="block.start" v-html="renderMemo(block.source, imageUrl)"></div>
    </template>
  </div>
</template>

<script setup vapor lang="ts">
import { computed, nextTick, onBeforeUnmount, ref } from "vue";
import { insertAtCursor } from "@/utils/insertAtCursor.ts";
import { insertMemoImage, joinMemo, type MemoBlock, splitMemo } from "@/utils/memoBlocks.ts";
import { renderMemo } from "@/utils/memoRender.ts";

/** What the page around it can call */
export interface MemoRichTextApi {
  insertImage: (name: string) => Promise<void>;
  insertText: (value: string) => Promise<void>;
  finish: () => void;
  /** Edits the last text */
  editEnd: () => Promise<void>;
}

/**
 * Shows a memo with its images and formatting. The text between two images turns into an input
 * when it is tapped, while everything around it stays as it is.
 */
const props = defineProps<{
  text: string;
  editable: boolean;
  imageUrl: (name: string) => string;
  placeholder: string;
  label: string;
  maxLength: number;
}>();

const emit = defineEmits<{
  edited: [text: string];
  /** An image was tapped */
  image: [name: string];
  pasted: [event: ClipboardEvent];
  /** The user went in or out of a text */
  editing: [active: boolean];
  save: [];
}>();

defineOptions({ name: "MemoRichText" });

interface ShownBlock {
  key: string;
  image: string | null;
  active: boolean;
  source: string;
  start: number;
}

/** The text that is being edited: `before` ends with an image or is empty, `after` starts with one */
const active = ref<{ before: string; after: string; start: number } | null>(null);
let input: HTMLTextAreaElement | null = null;
/** Where the cursor was last, for an image that is added later */
let lastPosition: number | null = null;
/** An image that was just added. It pushes the cursor down when it appears. */
let addedImage = "";
let blurTimer: ReturnType<typeof setTimeout> | undefined;

function setInput(el: unknown) {
  input = el as HTMLTextAreaElement | null;
}

function shown(text: string, offset: number, blocks: MemoBlock[], prefix: string): ShownBlock[] {
  return blocks.map((block, i) => ({
    key: `${prefix}${i}${block.image ?? ""}`,
    image: block.image,
    active: false,
    source: text.slice(block.start, block.end),
    start: block.start + offset,
  }));
}

const blocks = computed<ShownBlock[]>(() => {
  const now = active.value;
  if (!now) return shown(props.text, 0, splitMemo(props.text), "all");
  return [
    // Without the empty text next to the one being edited
    ...shown(now.before, 0, splitMemo(now.before).slice(0, -1), "before"),
    { key: "active", image: null, active: true, source: "", start: now.start },
    ...shown(now.after, props.text.length - now.after.length, splitMemo(now.after).slice(1), "after"),
  ];
});

const growsAlone = typeof CSS !== "undefined" && CSS.supports?.("field-sizing", "content");

function grow(el: HTMLTextAreaElement) {
  if (growsAlone) return;
  el.style.height = "auto";
  el.style.height = `${el.scrollHeight}px`;
}

/** Edits the text block at an index of splitMemo(text) */
async function edit(text: string, index: number, cursor?: number) {
  const parts = splitMemo(text);
  const block = parts[index];
  if (!block || block.image !== null) return;
  const next = parts[index + 1];
  const wasActive = active.value !== null;
  active.value = {
    before: text.slice(0, parts[index - 1]?.end ?? 0),
    after: next ? text.slice(next.start) : "",
    start: block.start,
  };
  if (!wasActive) emit("editing", true);
  await nextTick();
  const el = input;
  if (!el) return;
  el.value = text.slice(block.start, block.end);
  grow(el);
  el.focus();
  const position = cursor ?? el.value.length;
  el.setSelectionRange(position, position);
}

function onInput() {
  const el = input;
  const now = active.value;
  if (!el || !now) return;
  grow(el);
  now.start = now.before === "" ? 0 : now.before.length + 2;
  emit("edited", joinMemo(now.before, el.value, now.after));
}

/** Shows the edited text as rendered again */
function finish() {
  clearTimeout(blurTimer);
  const el = input;
  if (!active.value) return;
  if (el) lastPosition = active.value.start + el.selectionStart;
  active.value = null;
  emit("editing", false);
}

function onBlur() {
  clearTimeout(blurTimer);
  // The tap that took the focus away has to arrive before the layout changes. Going to another
  // app or the image picker keeps the element focused.
  blurTimer = setTimeout(() => {
    if (document.activeElement !== input) finish();
  }, 200);
}

function onKeydown(event: KeyboardEvent) {
  if (event.isComposing) return;
  if (event.key === "Escape") finish();
  if ((event.ctrlKey || event.metaKey) && event.key.toLowerCase() === "s") {
    event.preventDefault();
    emit("save");
  }
}

/** Position in the source that belongs to a tap on rendered text */
function cursorAt(event: MouseEvent, source: string): number | undefined {
  const caret = document.caretPositionFromPoint?.(event.clientX, event.clientY);
  if (caret?.offsetNode.nodeType !== Node.TEXT_NODE) return undefined;
  const found = source.indexOf(caret.offsetNode.textContent ?? "");
  return found < 0 ? undefined : found + caret.offset;
}

function onClick(event: MouseEvent) {
  const target = event.target as Element;
  const link = target.closest("a");
  if (link) {
    event.preventDefault();
    if (["http:", "https:", "mailto:", "tel:"].includes(link.protocol)) window.open(link.href, "_blank", "noopener,noreferrer");
    return;
  }
  // Images inside of a sentence
  const image = target instanceof HTMLImageElement
    ? blockImages().find((name) => new URL(props.imageUrl(name), window.location.href).href === target.src)
    : undefined;
  if (image) {
    emit("image", image);
    return;
  }
  // Selecting text to copy it is no wish to edit
  if (!props.editable || target === input || window.getSelection()?.isCollapsed === false) return;
  const start = target.closest<HTMLElement>("[data-start]")?.dataset.start;
  const parts = splitMemo(props.text);
  const index = start === undefined
    ? parts.length - 1
    : parts.findIndex((block) => block.image === null && block.start === Number(start));
  const block = parts[index];
  if (block) void edit(props.text, index, cursorAt(event, props.text.slice(block.start, block.end)));
}

function blockImages(): string[] {
  return [...props.text.matchAll(/\]\(\s*<?assets\/([^)>\s]+)/g)].map((match) => {
    try {
      return decodeURIComponent(match[1] ?? "");
    } catch {
      return match[1] ?? "";
    }
  });
}

function onImageLoad(name: string) {
  if (name !== addedImage) return;
  addedImage = "";
  if (input && document.activeElement === input) input.scrollIntoView({ block: "nearest" });
}

/** Adds an image where the cursor is or was. Goes on after it when a text was being edited. */
async function insertImage(name: string) {
  const el = input;
  const now = active.value;
  const position = now && el ? now.start + el.selectionStart : lastPosition ?? props.text.length;
  const { text, end } = insertMemoImage(props.text, position, name);
  emit("edited", text);
  lastPosition = end;
  addedImage = name;
  if (now) await edit(text, splitMemo(text).findIndex((block) => block.end === end && block.image === name) + 1, 0);
}

/** Adds text where the cursor is or was, and goes on editing there */
async function insertText(value: string) {
  if (!active.value) {
    const position = lastPosition ?? props.text.length;
    const parts = splitMemo(props.text);
    const index = parts.findIndex((block) => block.image === null && position <= block.end);
    const block = parts[index];
    await (block ? edit(props.text, index, Math.max(0, position - block.start)) : edit(props.text, parts.length - 1));
  }
  if (!input) return;
  if (insertAtCursor(input, value)) return;
  onInput();
}

defineExpose<MemoRichTextApi>({
  insertImage,
  insertText,
  finish,
  editEnd: () => edit(props.text, splitMemo(props.text).length - 1),
});

onBeforeUnmount(() => clearTimeout(blurTimer));
</script>

<style scoped>
.memo-content {
  flex: 1;
  box-sizing: border-box;
  width: 100%;
  min-height: 0;
  max-width: 50rem;
  margin: 0 auto;
  padding: var(--space-4);
  overflow: auto;
  overscroll-behavior: contain;
  color: var(--textPrimary);
  font-size: var(--text-base);
  line-height: 1.6;
  overflow-wrap: anywhere;
}

.memo-content.editable {
  cursor: text;
}

.memo-part {
  display: block;
  box-sizing: border-box;
  width: 100%;
  margin: 0 0 var(--space-3);
  padding: 0;
  overflow: hidden;
  border: none;
  outline: none;
  background: transparent;
  color: inherit;
  font: inherit;
  resize: none;
  field-sizing: content;
}

.memo-empty {
  min-height: 1.6em;
  color: var(--textSecondary);
}

.memo-content :deep(img) {
  max-width: 100%;
  height: auto;
  border-radius: var(--radius-xl);
  cursor: zoom-in;
  -webkit-touch-callout: none;
}

.memo-content .memo-picture {
  display: block;
  margin-bottom: var(--space-3);
}

.memo-text :deep(:first-child) {
  margin-top: 0;
}

.memo-text :deep(:is(h1, h2, h3, h4)) {
  margin: var(--space-4) 0 var(--space-2);
  font-size: var(--text-lg);
  font-weight: var(--weight-bold);
}

.memo-text :deep(h1) {
  font-size: var(--text-2xl);
}

.memo-text :deep(h2) {
  font-size: var(--text-xl);
}

.memo-text :deep(:is(p, ul, ol, blockquote, pre, table)) {
  margin: 0 0 var(--space-3);
}

.memo-text :deep(:is(ul, ol)) {
  padding-left: var(--space-6);
}

.memo-text :deep(a) {
  color: var(--primaryText);
}

.memo-text :deep(blockquote) {
  padding-left: var(--space-3);
  border-left: 3px solid var(--divider);
  color: var(--textSecondary);
}

.memo-text :deep(pre) {
  padding: var(--space-3);
  overflow-x: auto;
  border-radius: var(--radius-md);
  background: var(--surfaceSecondary);
}

.memo-text :deep(:is(th, td)) {
  padding: var(--space-1) var(--space-2);
  border: 1px solid var(--divider);
}
</style>
