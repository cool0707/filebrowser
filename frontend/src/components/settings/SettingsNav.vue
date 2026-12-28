<template>
  <nav class="settings-nav" :aria-label="t('general.settings', { suffix: '' })">
    <section v-for="group in groups" :key="group.scope" class="settings-nav__group">
      <h3 class="settings-nav__title">{{ group.label }}</h3>
      <p class="settings-nav__hint">{{ group.hint }}</p>
      <a
        v-for="page in group.pages"
        :id="`${page.id}-sidebar`"
        :key="page.id"
        class="settings-nav__item"
        :class="{ 'active-settings': page.id === activeView }"
        :aria-current="page.id === activeView ? 'page' : undefined"
        :href="`#${page.id}`"
        @click.prevent="open(page.id)"
      >
        <i class="material-symbols-outlined">{{ page.icon }}</i>
        <span>{{ page.label() }}</span>
      </a>
    </section>
  </nav>
</template>

<script setup vapor lang="ts">
import { computed } from "vue";
import { useI18n } from "@/i18n/index.ts";
import { state, mutations } from "@/store/index.ts";
import { router } from "@/router/index.ts";
import { settingsGroups } from "@/utils/settingsPages.ts";

const { t } = useI18n();
const groups = computed(() => settingsGroups(state.user));
const activeView = computed(() => state.activeSettingsView);

function open(id: string) {
  mutations.closeHovers();
  mutations.closeTopPrompt();
  void router.push({ path: "/settings", hash: `#${id}` });
}
</script>

<style scoped>
.settings-nav {
  display: flex;
  flex-direction: column;
  gap: var(--space-4);
  padding: var(--space-3) var(--space-2);
}

.settings-nav__title,
.settings-nav__hint {
  margin: 0;
  padding-inline: var(--space-3);
  text-align: start;
}

.settings-nav__title {
  color: var(--textPrimary);
  font-size: var(--text-base);
  font-weight: var(--weight-bold);
}

.settings-nav__hint {
  margin-bottom: var(--space-1);
  color: var(--textSecondary);
  font-size: var(--text-xs);
}

.settings-nav__item {
  display: flex;
  align-items: center;
  gap: var(--space-3);
  min-height: 2.85em;
  padding: var(--space-1) var(--space-3);
  box-sizing: border-box;
  border-radius: var(--radius-full);
  color: var(--textPrimary);
  text-decoration: none;
}

.settings-nav__item i {
  font-size: var(--symbol-lg);
}

.settings-nav__item.active-settings {
  background: var(--primaryColor);
  color: var(--onPrimary);
}

@media (hover: hover) {
  .settings-nav__item:hover:not(.active-settings) {
    background: var(--hoverOverlay);
  }
}
</style>
