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

<script setup lang="ts">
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
  gap: 1.25em;
  padding: 0.75em 0.5em;
}

.settings-nav__title,
.settings-nav__hint {
  margin: 0;
  padding-inline: 0.85rem;
  text-align: start;
}

.settings-nav__title {
  color: var(--textPrimary);
  font-size: 1em;
  font-weight: 600;
}

.settings-nav__hint {
  margin-bottom: 0.35em;
  color: var(--textSecondary);
  font-size: 0.8em;
}

.settings-nav__item {
  display: flex;
  align-items: center;
  gap: 0.85em;
  min-height: 2.85em;
  padding: 0.35em 0.85rem;
  box-sizing: border-box;
  border-radius: 2em;
  color: var(--textPrimary);
  text-decoration: none;
}

.settings-nav__item i {
  font-size: 1.35em;
}

.settings-nav__item.active-settings {
  background: var(--primaryColor);
  color: white;
}

@media (hover: hover) {
  .settings-nav__item:hover:not(.active-settings) {
    background: var(--hoverOverlay);
  }
}
</style>
