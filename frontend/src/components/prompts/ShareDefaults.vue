<template>
  <div class="card-content">
    <div v-if="loading" class="loading-hint">{{ t("general.loading") }}</div>

    <ShareOptionsForm
      v-else
      v-model="values"
      enforceable
      :enforced="enforced"
      :read-only-source="false"
      @enforced-change="({ field, value }) => onEnforcedChange(field, value)"
      @customize-sidebar-links="openSidebarLinksCustomization"
    />
  </div>

  <DialogActions :cancel-disabled="saving" :confirm-disabled="saving || loading" @confirm="save" />
</template>

<script setup vapor>
import { onBeforeUnmount, onMounted, ref } from "vue";
import { useI18n } from "@/i18n/index.ts";
import { notify } from "@/notify/index.ts";
import { mutations } from "@/store/index.ts";
import { eventBus } from "@/store/eventBus.ts";
import { getShareDefaults, patchShareDefaults } from "@/api/settings.js";
import ShareOptionsForm from "@/components/share/ShareOptionsForm.vue";
import {
  emptyShareDefaultsEnforced,
  emptyShareDefaultsValues,
  shareDefaultsFromApi,
  shareDefaultsToApiPayload,
} from "@/utils/shareDefaultsForm.js";
import DialogActions from "@/components/DialogActions.vue";

defineProps({
  promptId: {
    type: [String, Number],
    default: null,
  },
});

const { t } = useI18n();

const loading = ref(true);
const saving = ref(false);
const values = ref(emptyShareDefaultsValues());
const enforced = ref(emptyShareDefaultsEnforced());

function close() {
  mutations.closeTopPrompt();
}

function applyResponse(data) {
  values.value = shareDefaultsFromApi(data.values || {});
  enforced.value = {
    ...emptyShareDefaultsEnforced(),
    ...(data.enforced || {}),
  };
}

async function load() {
  loading.value = true;
  try {
    const data = await getShareDefaults();
    applyResponse(data);
  } catch (e) {
    notify.showError(e);
    console.error(e);
  } finally {
    loading.value = false;
  }
}

function onEnforcedChange(field, value) {
  enforced.value = {
    ...enforced.value,
    [field]: value,
  };
}

function handleSidebarLinksUpdate(data) {
  if (!data?.sidebarLinks) {
    return;
  }
  values.value = {
    ...values.value,
    sidebarLinks: [...data.sidebarLinks],
  };
}

function openSidebarLinksCustomization() {
  mutations.showPrompt({
    name: "sidebarLinks",
    props: {
      context: "share",
      shareData: {
        hash: "share-defaults",
        sidebarLinks: values.value.sidebarLinks,
      },
    },
  });
}

async function save() {
  if (saving.value || loading.value) {
    return;
  }
  saving.value = true;
  try {
    await patchShareDefaults({
      ...shareDefaultsToApiPayload(values.value),
      enforced: enforced.value,
    });
    notify.showSuccess(t("general.saved"));
    close();
  } catch (e) {
    notify.showError(e);
    console.error(e);
    await load();
  } finally {
    saving.value = false;
  }
}

onMounted(() => {
  eventBus.on("shareSidebarLinksUpdated", handleSidebarLinksUpdate);
  void load();
});

onBeforeUnmount(() => {
  eventBus.off("shareSidebarLinksUpdated", handleSidebarLinksUpdate);
});
</script>
