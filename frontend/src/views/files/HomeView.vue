<template>
  <div class="listing-view-root no-select" :style="{ 'padding-top': isMobile ? '3.4em' : '7.25rem' }">
    <div ref="list" class="listing-items" :class="viewMode" :style="itemStyles">
      <div><h2>{{ t("general.folders") }}</h2></div>
      <div class="folder-items firstGroup lastGroup" role="group" :aria-label="t('general.folders')">
        <router-link
          v-for="item in items"
          :key="item.name"
          :to="buildItemUrl(item.name, '/')"
          class="listing-item clickable no-select"
          :class="{ 'mobile-item': isMobile }"
          :aria-label="item.name"
          data-dir="true"
        >
          <div :class="{ 'gallery-div': viewMode === 'gallery' }">
            <Icon mimetype="directory" :filename="item.name" />
          </div>
          <div class="text">
            <p class="name"><span :title="item.name">{{ item.name }}</span></p>
            <p v-if="isMobile && isListMode" class="details">
              <time v-if="item.modified" :datetime="item.modified">{{ getters.getTime(item.modified) }}</time>
              <span v-if="item.modified">{{ getHumanReadableFilesize(item.size) }}</span>
            </p>
            <template v-else>
              <p class="size">{{ item.modified ? getHumanReadableFilesize(item.size) : "" }}</p>
              <p class="modified"><time :datetime="item.modified">{{ item.modified ? getters.getTime(item.modified) : "" }}</time></p>
            </template>
            <p v-if="isListMode && state.user.showTypeColumn" class="kind">{{ t("general.folder") }}</p>
            <p v-if="isListMode && state.user.showCreationDateColumn" class="created">{{ item.created ? getters.getTime(item.created) : "" }}</p>
          </div>
          <!-- Keeps the columns below their titles -->
          <span v-if="isListMode && !isMobile && state.user.quickDownload" class="image-preview"></span>
        </router-link>
      </div>
    </div>
  </div>
</template>

<script setup vapor lang="ts">
import { computed, useTemplateRef } from "vue";
import Icon from "@/components/files/Icon.vue";
import { useListingLayout } from "@/composables/useListingLayout.ts";
import { useI18n } from "@/i18n/index.ts";
import { getters, state } from "@/store/index.ts";
import { getHumanReadableFilesize } from "@/utils/filesizes.js";
import { isHomeListing } from "@/utils/homeListing.ts";
import { buildItemUrl } from "@/utils/url.js";

/**
 * The registered sources side by side, like the folders of a common parent.
 * That parent doesn't exist on the server, so nothing can be created, selected or changed here.
 */
defineOptions({ name: "homeView", inheritAttrs: false });

const { t } = useI18n();
const list = useTemplateRef<HTMLElement>("list");
const { itemStyles } = useListingLayout({ container: list });

const isMobile = computed(() => getters.isMobile());
const viewMode = computed(() => getters.viewMode());
const isListMode = computed(() => ["list", "compact"].includes(viewMode.value));
// The folder that was open before can still be there for a moment
const items = computed(() => (isHomeListing(state.req) ? state.req.items : []));
</script>

<style scoped>
.listing-view-root {
  padding: 0 var(--space-1);
}

.listing-view-root:has(.listing-items:is(.list, .compact)) {
  padding: 0 var(--space-3);
}
</style>
