<template>
  <div class="wopi-editor">
    <!-- The access token reaches the editor in a form post, never in the URL. -->
    <form v-if="session" ref="form" :action="editorUrl" method="post" :target="frameName" class="wopi-form">
      <input name="access_token" :value="session.accessToken" type="hidden" />
      <input name="access_token_ttl" :value="session.accessTokenTtl" type="hidden" />
    </form>
    <iframe v-if="session" :name="frameName" :title="req.name" class="wopi-frame"
      allow="clipboard-read *; clipboard-write *; fullscreen" allowfullscreen></iframe>
    <p v-if="!loaded && !failed" class="wopi-loading">{{ t("general.loading", { suffix: "..." }) }}</p>
  </div>
  <EditorCloseButton v-if="showCloseButton" :slide-in="floatIn" @press="close" />
</template>

<script setup vapor>
import { computed, nextTick, onBeforeUnmount, onMounted, ref, useTemplateRef } from "vue";
import { useI18n } from "@/i18n/index.ts";
import { router } from "@/router/index.ts";
import { state, mutations, getters } from "@/store/index.ts";
import { removeLastDir } from "@/utils/url.js";
import { wopiApi } from "@/api/index.js";
import { wopiEditorUrl } from "@/utils/wopiEditorUrl.ts";
import EditorCloseButton from "@/components/files/EditorCloseButton.vue";

defineOptions({ inheritAttrs: false });

const { t } = useI18n();
const formRef = useTemplateRef("form");

const session = ref(null);
const loaded = ref(false);
const failed = ref(false);
const floatIn = ref(false);
const path = ref("");
const frameName = ref(`wopi-frame-${Math.random().toString(36).slice(2)}`);

const req = computed(() => state.req);

// The editor follows FileBrowser's theme when it opens (see wopiEditorUrl)
const editorUrl = computed(() => session.value ? wopiEditorUrl(session.value.actionUrl, session.value.product, getters.isDarkMode()) : "");

const editorOrigin = computed(() => session.value ? new URL(session.value.actionUrl).origin : "");

// Collabora draws its own close button (closebutton=1) and posts UI_Close;
// without a session there is no editor, and this button is the way out.
const showCloseButton = computed(() => failed.value || (session.value !== null && session.value.product !== "collabora"));

function frameWindow() {
  return document.querySelector(`iframe[name="${frameName.value}"]`)?.contentWindow;
}

function postToEditor(messageId, values = {}) {
  const target = frameWindow();
  if (!target || !editorOrigin.value) return;
  target.postMessage(JSON.stringify({
    MessageId: messageId,
    SendTime: Date.now(),
    Values: values,
  }), editorOrigin.value);
}

function onMessage(event) {
  if (!session.value || event.origin !== editorOrigin.value) return;
  let msg = event.data;
  if (typeof msg === "string") {
    try {
      msg = JSON.parse(msg);
    } catch {
      return;
    }
  }
  switch (msg?.MessageId) {
    case "App_LoadingStatus":
      if (msg.Values?.Status === "Frame_Ready" || msg.Values?.Status === "Document_Loaded") {
        loaded.value = true;
        postToEditor("Host_PostmessageReady");
      }
      break;
    case "UI_Close":
      close();
      break;
  }
}

function close() {
  mutations.replaceRequest({});
  const uri = `${removeLastDir(state.route.path)}/`;
  const filename = path.value.split("/").pop() || "";
  void router.push({ path: uri, hash: `#${filename}` });
}

onMounted(async () => {
  path.value = state.req.path;
  window.addEventListener("message", onMessage);
  try {
    session.value = await wopiApi.getSession(state.req);
    await nextTick();
    formRef.value.submit();
    setTimeout(() => {
      floatIn.value = true;
    }, 100);
  } catch (error) {
    console.error("Error opening the WOPI editor:", error);
    failed.value = true;
    floatIn.value = true;
  }
});

onBeforeUnmount(() => {
  window.removeEventListener("message", onMessage);
});
</script>

<style scoped>
.wopi-editor {
  position: relative;
  width: 100%;
  height: 100vh;
}

.wopi-form {
  display: none;
}

.wopi-frame {
  display: block;
  width: 100%;
  height: 100%;
  border: 0;
}

.wopi-loading {
  position: absolute;
  top: 1em;
  left: 0;
  right: 0;
  text-align: center;
}
</style>
