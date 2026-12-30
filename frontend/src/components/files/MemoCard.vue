<template>
  <div
    class="memo-card"
    :class="{ large, tinted: !!color }"
    :style="color ? { '--memo-color': color } : undefined"
    :title="name"
  >
    <p v-if="text" class="memo-text">{{ text }}</p>
    <!-- Nothing to read: hidden, empty, only a picture, damaged or still loading -->
    <p v-else class="memo-text memo-name">
      <i v-if="preview?.memo?.hidden" class="material-symbols" :title="t('memo.hideText')">visibility_off</i>
      <span>{{ title }}</span>
    </p>
    <img v-if="imageUrl" class="memo-image" :src="imageUrl" alt="" loading="lazy" decoding="async" @error="imageFailed = true" />
  </div>
</template>

<script setup vapor lang="ts">
import { computed, onBeforeUnmount, ref, shallowRef, watch } from "vue";
import { memoImageUrlFromPreview } from "@/api/memo.ts";
import { useI18n } from "@/i18n/index.ts";
import { MEMO_EXTENSION, memoColorValue, memoPlainText } from "@/utils/memo.ts";
import { fetchTextPreview, releaseTextPreview } from "@/utils/textPreview.ts";
import type { TextPreviewPayload } from "@/utils/textPreviewRender.ts";

const props = defineProps<{
  /** Address of the text preview of the memo */
  previewUrl: string;
  modified?: string;
  name: string;
  /** True once the card is near the visible part of the list */
  load: boolean;
  large?: boolean;
}>();

defineOptions({ name: "MemoCard" });

const { t } = useI18n();

/** A card shows a few lines, not the whole preview */
const MAX_LENGTH = 1500;

const preview = shallowRef<TextPreviewPayload | null>(null);
const imageFailed = ref(false);
const wasInView = ref(props.load);
let held: { url: string; modified: string | null } | null = null;

const text = computed(() => memoPlainText(preview.value?.content ?? "").slice(0, MAX_LENGTH));
const title = computed(() =>
  props.name.toLowerCase().endsWith(MEMO_EXTENSION) ? props.name.slice(0, -MEMO_EXTENSION.length) : props.name);
const color = computed(() => memoColorValue(preview.value?.memo?.color));
const imageUrl = computed(() => {
  const image = preview.value?.memo?.image;
  if (!image || imageFailed.value || !held) return "";
  return memoImageUrlFromPreview(held.url, image, held.modified ?? "");
});

function release() {
  if (held) releaseTextPreview(held.url, held.modified);
  held = null;
}

watch(() => props.load, (load) => {
  if (load) wasInView.value = true;
});

watch([wasInView, () => props.previewUrl, () => props.modified], async () => {
  if (!wasInView.value) return;
  release();
  const request = { url: props.previewUrl, modified: props.modified ?? null };
  held = request;
  try {
    const result = await fetchTextPreview(request.url, request.modified);
    if (held !== request) return;
    imageFailed.value = false;
    preview.value = result;
  } catch {
    if (held === request) preview.value = null;
  }
}, { immediate: true });

onBeforeUnmount(release);
</script>

<style scoped>
/* As high as the cards of other files, which have three lines or a symbol */
.memo-card {
  display: flex;
  flex: 1;
  align-items: flex-start;
  gap: var(--space-2);
  min-width: 0;
  height: max(var(--icon-size), 3.6em);
}

.memo-card.tinted::before {
  content: "";
  position: absolute;
  inset: 0;
  background: color-mix(in srgb, var(--memo-color) 20%, transparent);
  pointer-events: none;
}

.memo-text {
  position: relative;
  display: -webkit-box;
  flex: 1;
  min-width: 0;
  margin: 0;
  overflow: hidden;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 3;
  line-clamp: 3;
  line-height: 1.2;
  white-space: pre-line;
  overflow-wrap: anywhere;
}

.memo-name {
  color: var(--textSecondary);
}

/* Lists make the symbols of gallery cards large */
.memo-card .memo-name i.material-symbols {
  display: inline;
  margin-right: var(--space-1);
  padding: 0;
  font-size: 1em;
  vertical-align: middle;
}

.memo-card .memo-name span {
  display: inline;
}

.memo-image {
  position: relative;
  flex-shrink: 0;
  height: 100%;
  aspect-ratio: 1;
  border-radius: var(--radius-sm);
  object-fit: cover;
}

.memo-card.large {
  flex-direction: column-reverse;
  align-items: stretch;
  width: 100%;
  height: 100%;
  padding: var(--space-3);
  box-sizing: border-box;
}

.memo-card.large .memo-text {
  display: block;
}

.memo-card.large .memo-image {
  width: 100%;
  height: 50%;
  aspect-ratio: auto;
}
</style>
