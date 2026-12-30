<template>
  <!-- Phones have no room for three buttons, one button goes through the views -->
  <button
    v-if="isMobile"
    type="button"
    class="view-button"
    :title="locked ? t('profileSettings.enforcedByAdmin') : t('buttons.switchView')"
    :aria-label="t('buttons.switchView')"
    :disabled="locked"
    @click="select(nextView)"
  >
    <svg viewBox="0 0 24 24" aria-hidden="true"><path :d="current.shape" /></svg>
  </button>
  <div v-else class="view-switch" role="group" :aria-label="t('buttons.switchView')">
    <button
      v-for="view in views"
      :key="view.id"
      type="button"
      :title="locked ? t('profileSettings.enforcedByAdmin') : view.label"
      :aria-label="view.label"
      :aria-pressed="view === current"
      :disabled="locked"
      @click="select(view)"
    >
      <i v-if="view === current" class="material-symbols" aria-hidden="true">check</i>
      <svg viewBox="0 0 24 24" aria-hidden="true"><path :d="view.shape" /></svg>
    </button>
  </div>
</template>

<script setup vapor lang="ts">
import { computed } from "vue";
import { useI18n } from "@/i18n/index.ts";
import { getters, mutations, state } from "@/store/index.ts";

defineOptions({ name: "ViewSwitch" });

interface View {
  id: "list" | "normal" | "gallery";
  label: string;
  /** Drawn on whole pixels: the gaps of the font symbols close up at this size */
  shape: string;
}

const { t } = useI18n();

const isMobile = computed(() => getters.isMobile());
const locked = computed(() => getters.viewModeChangeLocked());

const list = computed<View>(() => ({
  id: "list",
  label: t("buttons.listView"),
  shape: "M4 6h16v2H4zM4 11h16v2H4zM4 16h16v2H4z",
}));
const normal = computed<View>(() => ({
  id: "normal",
  label: t("buttons.normalView"),
  shape: "M3 6h4v4H3zM10 6h4v4h-4zM17 6h4v4h-4zM3 14h4v4H3zM10 14h4v4h-4zM17 14h4v4h-4z",
}));
const gallery = computed<View>(() => ({
  id: "gallery",
  label: t("buttons.galleryView"),
  shape: "M4 4h7v7H4zM6 6v3h3V6zM13 4h7v7h-7zM15 6v3h3V6zM4 13h7v7H4zM6 15v3h3v-3zM13 13h7v7h-7zM15 15v3h3v-3z",
}));
const views = computed(() => [list.value, normal.value, gallery.value]);

/** compact is a small list and icons a small gallery, see StatusBar.adjustViewMode */
const current = computed(() => {
  const mode = getters.viewMode();
  if (mode === "list" || mode === "compact") return list.value;
  return mode === "gallery" || mode === "icons" ? gallery.value : normal.value;
});
const nextView = computed(() => {
  if (current.value === list.value) return normal.value;
  return current.value === normal.value ? gallery.value : list.value;
});

function select(view: View) {
  if (view.id === current.value.id) return;
  const size = state.user?.gallerySize ?? 5;
  let viewMode: string = view.id;
  if (view.id === "list" && size <= 3) viewMode = "compact";
  if (view.id === "gallery" && size <= 4) viewMode = "icons";
  mutations.closeHovers();
  mutations.updateDisplayPreferences({ viewMode });
  void mutations.updateCurrentUser({ viewMode });
}
</script>

<style scoped>
button {
  display: flex;
  align-items: center;
  justify-content: center;
  box-sizing: border-box;
  margin: 0;
  padding: 0;
  border: 0;
  background: transparent;
  color: var(--textPrimary);
  cursor: pointer;
  transition: background-color 0.2s ease;
}

button:disabled {
  cursor: not-allowed;
  opacity: 0.5;
}

svg {
  flex-shrink: 0;
  width: var(--symbol-lg);
  height: var(--symbol-lg);
  fill: currentcolor;
  fill-rule: evenodd;
}

.view-button {
  flex-shrink: 0;
  width: 2.75rem;
  height: 2.75rem;
  border-radius: 50%;
}

.view-switch {
  display: flex;
  flex-shrink: 0;
  box-sizing: border-box;
  height: var(--control-height);
  overflow: hidden;
  border: var(--borderWidth) solid var(--inputBorder);
  border-radius: var(--radius-control);
}

.view-switch button {
  gap: var(--space-1);
  padding: 0 var(--space-3);
}

.view-switch button + button {
  border-left: var(--borderWidth) solid var(--inputBorder);
}

.view-switch button[aria-pressed="true"] {
  background: var(--selectedBackground);
}

.view-switch button:focus-visible {
  outline: 2px solid var(--primaryColor);
  outline-offset: -3px;
}

.view-switch i {
  font-size: var(--symbol-md);
}
</style>
