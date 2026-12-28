<template>
  <SidebarLinksEditor
    embedded
    :mode="context"
    :share-data="shareData"
    :show-prompt-actions="true"
    @save="saveLinks"
    @cancel="closeTopPrompt"
  />
</template>

<script setup vapor>
import { onMounted } from "vue";
import { useI18n } from "@/i18n/index.ts";
import { notify } from "@/notify/index.ts";
import { mutations } from "@/store/index.ts";
import { shareApi } from "@/api/index.js";
import { eventBus } from "@/store/eventBus.ts";
import SidebarLinksEditor from "@/components/sidebar/SidebarLinksEditor.vue";

const props = defineProps({
  promptId: {
    type: [String, Number],
    default: null,
  },
  context: {
    type: String,
    default: "user",
  },
  shareData: {
    type: Object,
    default: null,
  },
});

const { t } = useI18n();

function closeTopPrompt() {
  mutations.closeTopPrompt();
}

async function saveLinks({ links, showToolsInSidebar }) {
  try {
    if (props.context === "share") {
      const hash = props.shareData?.hash;
      // Share Defaults and unsaved new shares persist sidebar links through their parent form.
      if (hash && hash !== "share-defaults" && hash !== "new") {
        const payload = {
          hash,
          sidebarLinks: links,
        };

        await shareApi.create(payload);
      }

      eventBus.emit("shareSidebarLinksUpdated", {
        hash,
        sidebarLinks: links,
      });
    } else {
      await mutations.updateCurrentUser({
        sidebarLinks: [...links],
        showToolsInSidebar,
      });
    }

    mutations.closeTopPrompt();
    notify.showSuccessToast(t("settings.settingsUpdated"));
  } catch (e) {
    notify.showError(e);
  }
}

onMounted(() => {
  if (props.context === "user") {
    void mutations.syncSidebarLinkDefaultsPolicy();
  }
});
</script>
