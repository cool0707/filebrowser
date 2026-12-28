<template>
  <!-- Conditionally render the DocumentEditor component -->
  <DocumentEditor v-if="ready" id="docEditor" :documentServerUrl="globalVars.onlyOfficeUrl" :config="clientConfig"
    :onLoadComponentError="onLoadComponentError" />
  <div v-else>
    <p>{{ t("general.loading", { suffix: "..." }) }}</p>
  </div>
  <EditorCloseButton :slide-in="floatIn" @press="close" />
</template>

<script setup vapor>
import { computed, onBeforeUnmount, onMounted, ref } from "vue";
import { useI18n } from "@/i18n/index.ts";
import { DocumentEditor } from "@onlyoffice/document-editor-vue";
import { globalVars } from "@/utils/constants.ts";
import { router } from "@/router/index.ts";
import { state, mutations, getters } from "@/store/index.ts";
import { removeLastDir } from "@/utils/url.js";
import { officeApi } from "@/api/index.js";
import { toStandardLocale } from "@/i18n/index.ts";
import EditorCloseButton from "@/components/files/EditorCloseButton.vue";

defineOptions({ inheritAttrs: false });

const { t } = useI18n();

const ready = ref(false);
const clientConfig = ref({ document: null, editorConfig: null });
const floatIn = ref(false);
const source = ref("");
const path = ref("");
const debugMode = ref(false);
const onlyOfficeUrl = computed(() => globalVars.onlyOfficeUrl);

function close() {
  const { path, source } = state.req;
  mutations.replaceRequest({});
  if (path) {
    state.pendingHighlight = { path, source };
  }
  void router.push({ path: `${removeLastDir(state.route.path)}/` });
}

function showDebugPrompt() {
  if (!debugMode.value) return;

  mutations.showPrompt({
    name: 'OfficeDebug',
    props: {
      onlyOfficeUrl: onlyOfficeUrl.value,
      source: source.value,
      path: path.value,
    },
  });
}

function onLoadComponentError(errorInfo) {
  console.error("OnlyOffice component load error:", errorInfo);
}

onMounted(async () => {
  source.value = state.req.source;
  path.value = state.req.path;

  // Show debug prompt if debug mode enabled
  if (state.user.debugOffice) {
    debugMode.value = true;
    showDebugPrompt();
  }

  // Perform the setup and fetch config from backend
  try {
    const configData = await officeApi.getConfig(state.req);
    configData.type = getters.isMobile() ? "mobile" : "desktop";
    clientConfig.value = configData;
    console.log("OnlyOffice client config received:", clientConfig.value);

    if (state.user?.locale !== "en") {
      clientConfig.value.editorConfig.lang = toStandardLocale(state.user.locale);
    }

    ready.value = true;

    setTimeout(() => {
      floatIn.value = true;
    }, 100);

  } catch (error) {
    console.error("Error during OnlyOffice setup:", error);
  }
});

onBeforeUnmount(() => {
  if (window.DocsAPI) delete window.DocsAPI;
  const iframes = document.querySelectorAll('iframe');
  for (const iframe of iframes) {
    if (iframe.src.includes('onlyoffice')) {
      iframe.remove();
    }
  }
});
</script>
