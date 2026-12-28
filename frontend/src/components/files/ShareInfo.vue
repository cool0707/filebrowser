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
            <strong>{{ $t("prompts.displayName") }}</strong> {{ req.name }}
          </div>
          <div class="share-info__box__element" :title="modTime">
            <strong>{{ $t("files.lastModified", { suffix: ":" }) }}</strong> {{ humanTime }}
          </div>
          <div class="share-info__box__element">
            <strong>{{ $t("general.size", { suffix: ":" }) }}</strong> {{ humanSize }}
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script>
import { state, getters } from "@/store/index.ts";
import { getHumanReadableFilesize } from "@/utils/filesizes.js";
import { getTypeInfo } from "@/utils/mimetype.js";

export default {
  name: "ShareInfo",
  props: {
    hash: {
      type: String,
      required: true,
    },
    token: {
      type: String,
      required: true,
    },
    subPath: {
      type: String,
      default: "/",
    },
  },
  computed: {
    showShareInfo() {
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
    },
    shareInfo() {
      return state.shareInfo;
    },
    req() {
      return state.req;
    },
    humanSize() {
      if (!state.req?.modified) return "";
      if (state.req.type === "directory") {
        return `${state.req.items.length} items (${getHumanReadableFilesize(state.req.size)})`;
      }
      return getHumanReadableFilesize(state.req.size);
    },
    humanTime() {
      if (!state.req?.modified) return "";
      return getters.getTime(state.req.modified);
    },
    modTime() {
      if (!state.req?.modified) return "";
      return new Date(Date.parse(state.req.modified)).toLocaleString();
    },
    isImage() {
      return state.req.type ? getTypeInfo(state.req.type).simpleType === "image" : false;
    },
    isMedia() {
      if (!state.req.type) return false;
      return (
        getTypeInfo(state.req.type).simpleType === "video" ||
        getTypeInfo(state.req.type).simpleType === "audio"
      );
    },
  },
  methods: {
  },
};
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

.share-info__box__element canvas {
  border: var(--borderWidth) solid var(--divider);
}

.button {
  display: inline-flex;
  align-items: center;
  gap: var(--space-2);
  margin: var(--space-1);
}

.button i {
  font-size: var(--symbol-md);
}

.card h3 {
  margin: 0;
}
</style>
