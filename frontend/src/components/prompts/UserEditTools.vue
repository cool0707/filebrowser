<template>
  <div class="card-content">
    <ToolsAccessEditor
      embedded
      :prompt-shell="false"
      mode="user"
      :model-value="policyItems"
      :user-tool-access="toolAccess"
      :show-prompt-actions="false"
      @update:user-tool-access="onToolAccessChange"
    />
  </div>
  <DialogActions @confirm="save" />
</template>

<script setup vapor>
import { computed, onBeforeUnmount, onMounted, ref } from "vue";
import { mutations, state } from "@/store/index.ts";
import { getToolAccessDefaults } from "@/api/settings.js";
import ToolsAccessEditor from "@/components/tools/ToolsAccessEditor.vue";
import {
  getUserEditSession,
  subscribeUserEditSession,
  updateUserEditSession,
} from "@/utils/userEditSession.js";
import { normalizeUserToolAccess } from "@/utils/toolAccess.js";
import DialogActions from "@/components/DialogActions.vue";

const defaultItems = ref([]);
const session = ref(null);
const sessionUnsubscribe = ref(null);

const toolAccess = computed(() => {
  const raw = session.value?.user?.toolAccess || {};
  return normalizeUserToolAccess(raw, policyItems.value);
});

const policyItems = computed(() => {
  if (defaultItems.value.length > 0) {
    return defaultItems.value;
  }
  return state.toolAccessDefaultsPolicy?.items || [];
});

async function loadDefaults() {
  try {
    await mutations.syncToolAccessDefaultsPolicy();
    const data = await getToolAccessDefaults();
    defaultItems.value = Array.isArray(data?.items) ? data.items : [];
  } catch {
    defaultItems.value = [];
  }
}

function onToolAccessChange(toolAccess) {
  if (!session.value?.user) {
    return;
  }
  updateUserEditSession({
    user: {
      ...session.value.user,
      toolAccess: normalizeUserToolAccess(toolAccess, policyItems.value),
    },
  });
}

function save() {
  mutations.closeTopPrompt();
}

onMounted(() => {
  session.value = getUserEditSession();
  sessionUnsubscribe.value = subscribeUserEditSession((localSession) => {
    session.value = localSession;
  });
  loadDefaults();
});

onBeforeUnmount(() => {
  if (sessionUnsubscribe.value) {
    sessionUnsubscribe.value();
    sessionUnsubscribe.value = null;
  }
});
</script>
