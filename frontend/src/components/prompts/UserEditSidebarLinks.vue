<template>
  <SidebarLinksEditor
    embedded
    mode="user"
    :initial-sidebar-links="sidebarLinks"
    :initial-show-tools-in-sidebar="showToolsInSidebar"
    :show-prompt-actions="true"
    @save="saveLinks"
    @cancel="closeTopPrompt"
  />
</template>

<script setup vapor>
import { computed, onMounted } from "vue";
import { mutations } from "@/store/index.ts";
import SidebarLinksEditor from "@/components/sidebar/SidebarLinksEditor.vue";
import {
  getUserEditSession,
  updateUserEditSession,
} from "@/utils/userEditSession.js";

const session = computed(() => getUserEditSession());

const sidebarLinks = computed(() => Array.isArray(session.value?.user?.sidebarLinks)
  ? session.value.user.sidebarLinks
  : []);

const showToolsInSidebar = computed(() => {
  const value = session.value?.user?.showToolsInSidebar;
  return typeof value === "boolean" ? value : true;
});

function closeTopPrompt() {
  mutations.closeTopPrompt();
}

function saveLinks({ links, showToolsInSidebar }) {
  if (!session.value?.user) {
    return;
  }
  updateUserEditSession({
    user: {
      ...session.value.user,
      sidebarLinks: [...links],
      showToolsInSidebar,
    },
  });
  mutations.closeTopPrompt();
}

onMounted(() => {
  void mutations.syncSidebarLinkDefaultsPolicy();
});
</script>
