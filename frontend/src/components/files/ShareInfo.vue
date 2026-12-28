<template>
  <div class="share-info">
    <div class="share-info__box">
      <div v-if="shareInfo.bannerUrl" class="banner">
        <img :src="shareInfo.bannerUrl" aria-hidden="true" />
      </div>
      <div v-if="shareInfo.title" class="share-info__box__element">
        <h3>{{ shareInfo.title }}</h3>
      </div>
      <div v-if="shareInfo.description" class="share-info__box__element">
        <p>{{ shareInfo.description }}</p>
      </div>

      <div>
        <hr v-if="shareInfo.bannerUrl || shareInfo.title || shareInfo.description" />
        <div v-if="showShareInfo">
          <div class="share-info__box__element">
            <strong>{{ t("prompts.displayName") }}</strong> {{ req.name }}
          </div>
          <div class="share-info__box__element" :title="modTime">
            <strong>{{ t("files.lastModified", { suffix: ":" }) }}</strong> {{ humanTime }}
          </div>
          <div class="share-info__box__element">
            <strong>{{ t("general.size", { suffix: ":" }) }}</strong> {{ humanSize }}
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup vapor>
import { computed } from "vue";
import { useI18n } from "@/i18n/index.ts";
import { state, getters } from "@/store/index.ts";
import { getHumanReadableFilesize } from "@/utils/filesizes.js";

const { t } = useI18n();

const showShareInfo = computed(() => {
  // Don't show file/folder info if req is not loaded or empty
  if (!state.req?.name) {
    return false;
  }
  if (state.shareInfo?.shareType !== 'normal') {
    return false;
  }
  if (!state.shareInfo?.isPasswordProtected) {
    return true
  }
  return state.shareInfo?.passwordValid
});

const shareInfo = computed(() => state.shareInfo);
const req = computed(() => state.req);

const humanSize = computed(() => {
  if (!state.req?.modified) return "";
  if (state.req.type === "directory") {
    return `${state.req.items.length} items (${getHumanReadableFilesize(state.req.size)})`;
  }
  return getHumanReadableFilesize(state.req.size);
});

const humanTime = computed(() => {
  if (!state.req?.modified) return "";
  return getters.getTime(state.req.modified);
});

const modTime = computed(() => {
  if (!state.req?.modified) return "";
  return new Date(Date.parse(state.req.modified)).toLocaleString();
});
</script>

<style scoped>
.banner {
  width: 100%;
  padding-bottom: var(--space-4);
}

.banner img {
  width: 100%;
}

.share-info {
  display: flex;
}

.share-info__box {
  width: 100%;
}

.share-info__box__element {
  margin: var(--space-2) 0;
}
</style>
