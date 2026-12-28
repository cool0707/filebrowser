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

<script>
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

export default {
  name: "user-edit-tools",
  components: {
    DialogActions,
    ToolsAccessEditor,
  },
  data() {
    return {
      defaultItems: [],
      session: null,
      sessionUnsubscribe: null,
    };
  },
  computed: {
    toolAccess() {
      const raw = this.session?.user?.toolAccess || {};
      return normalizeUserToolAccess(raw, this.policyItems);
    },
    policyItems() {
      if (this.defaultItems.length > 0) {
        return this.defaultItems;
      }
      return state.toolAccessDefaultsPolicy?.items || [];
    },
  },
  mounted() {
    this.session = getUserEditSession();
    this.sessionUnsubscribe = subscribeUserEditSession((session) => {
      this.session = session;
    });
    this.loadDefaults();
  },
  beforeUnmount() {
    if (this.sessionUnsubscribe) {
      this.sessionUnsubscribe();
      this.sessionUnsubscribe = null;
    }
  },
  methods: {
    async loadDefaults() {
      try {
        await mutations.syncToolAccessDefaultsPolicy();
        const data = await getToolAccessDefaults();
        this.defaultItems = Array.isArray(data?.items) ? data.items : [];
      } catch {
        this.defaultItems = [];
      }
    },
    onToolAccessChange(toolAccess) {
      if (!this.session?.user) {
        return;
      }
      updateUserEditSession({
        user: {
          ...this.session.user,
          toolAccess: normalizeUserToolAccess(toolAccess, this.policyItems),
        },
      });
    },
    closeTopPrompt() {
      mutations.closeTopPrompt();
    },
    save() {
      this.closeTopPrompt();
    },
  },
};
</script>
