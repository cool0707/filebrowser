<template>
  <div class="card-content api-content">
    <!-- API Token Section -->
    <div class="api-section">
      <button
        type="button"
        class="action api-key-button"
        @click.stop="copyToClipboard(name)"
        :aria-label="$t('buttons.copyToClipboard')"
        :title="$t('buttons.copyToClipboard')"
      >
        <span class="api-key-name">{{ name }}</span>
        <i class="material-symbols">content_paste</i>
      </button>
      <button
        type="button"
        class="action api-key-value-button"
        @click.stop="copyToClipboard(info.token)"
        :aria-label="$t('api.clickToCopyKey')"
        :title="$t('api.clickToCopyKey')"
      >
        <span class="api-key-value">{{ $t('api.clickToCopyKey') }}</span>
        <i class="material-symbols">content_paste</i>
      </button>
      <strong v-if="info.revoked">{{ $t("api.revoked") }}</strong>
    </div>

    <!-- Information Section -->
    <div class="api-section">
      <h3 class="section-title">{{ $t('general.info') }}</h3>
      <div class="info-item">
        <span class="info-label">{{ $t('api.createdAt') }}</span>
        <span class="info-value">{{ formatTime(info.issuedAt) }}</span>
      </div>
      <div class="info-item">
        <span class="info-label">{{ $t('api.expiresAt') }}</span>
        <span class="info-value">{{ formatTime(info.expiresAt) }}</span>
      </div>
    </div>

    <!-- Token Type or Permissions Section -->
    <div class="api-section" v-if="isMinimalToken">
      <p class="minimal-info">{{ $t('api.minimalInfo') }}</p>
    </div>

    <div class="api-section" v-if="displayPermissions">
      <h3 class="section-title">{{ $t('api.permissions') }}</h3>
      <div class="permissions-grid">
        <div
          v-for="(isEnabled, permission) in displayPermissions"
          :key="permission"
          class="permission-item"
        >
          <span class="permission-name">{{ permission }}</span>
          <span class="permission-status" :class="{ enabled: isEnabled, disabled: !isEnabled }">
            {{ isEnabled ? '✓' : '✗' }}
          </span>
        </div>
      </div>
    </div>
  </div>

  <div class="card-actions">
    <button
      type="button"
      class="button button--flat button--red"
      @click="deleteApi"
      :title="$t('general.delete')"
    >
      {{ $t('general.delete') }}
    </button>
  </div>
</template>

<script>
import { mutations } from "@/store/index.ts";
import { notify } from "@/notify/index.ts";
import { authApi } from "@/api/index.js";
import { eventBus } from "@/store/eventBus.ts";
import { copyToClipboard } from "@/utils/clipboard.js";

export default {
  name: "ActionApi",
  props: {
    promptId: {
      type: [String, Number],
      default: null,
    },
    name: {
      type: String,
      required: true,
    },
    info: {
      type: Object,
      required: true,
    },
  },
  computed: {
    isMinimalToken() {
      return !!this.info.minimal;
    },
    displayPermissions() {
      if (this.info?.Permissions && Object.keys(this.info.Permissions).length > 0) {
        return this.info.Permissions;
      }
      return null;
    },
  },
  methods: {
    async copyToClipboard(text) {
      await copyToClipboard(text);
    },
    formatTime(timestamp) {
      return new Date(timestamp * 1000).toLocaleDateString("en-US", {
        year: "numeric",
        month: "long",
        day: "numeric",
      });
    },
    async deleteApi() {
      // Dummy delete function, to be filled in later
      try {
        await authApi.deleteApiKey({ name: this.name });
        // Emit event to refresh API tokens list
        setTimeout(() => {
          eventBus.emit('apiKeysChanged');
        }, 10);
        mutations.closeTopPrompt();
        notify.showSuccessToast(this.$t("api.apiKeyDeleted"));
      } catch (error) {
        console.error(error);
      }
    },
  },
};
</script>
<style scoped>
.api-content {
  overflow-y: auto;
}

.api-section {
  margin-bottom: var(--space-8);
}

.api-section:last-child {
  margin-bottom: 0;
}

.api-key-button,
.api-key-value-button {
  display: flex;
  align-items: center;
  justify-content: space-between;
  width: 100%;
  padding: var(--space-3) var(--space-4);
  margin-top: var(--space-2);
  background-color: var(--surfaceSecondary);
  border: 1px solid var(--divider);
  border-radius: var(--radius-sm);
  transition: background-color 0.2s;
  cursor: pointer;
}

.api-key-name {
  font-family: monospace;
  font-size: var(--text-sm);
  font-weight: var(--weight-normal);
  color: var(--textPrimary);
  word-break: break-all;
  flex: 1;
  margin-right: var(--space-2);
}

.api-key-value {
  font-size: var(--text-sm);
  font-weight: var(--weight-normal);
  color: var(--textSecondary);
  flex: 1;
  margin-right: var(--space-2);
  font-style: italic;
}

.api-key-button .material-symbols,
.api-key-value-button .material-symbols {
  font-size: var(--symbol-md);
  color: var(--textSecondary);
  flex-shrink: 0;
}

.info-item {
  align-items: center;
  justify-content: space-between;
}

.info-label {
  font-weight: var(--weight-normal);
  color: var(--textSecondary);
  font-size: var(--text-sm);
}

.info-value {
  color: var(--textPrimary);
  font-size: var(--text-sm);
  text-align: right;
}

.minimal-info {
  font-style: italic;
  color: var(--textSecondary);
  margin-top: var(--space-3);
  padding: var(--space-3);
  background-color: var(--surfaceSecondary);
  border-radius: var(--radius-sm);
  line-height: 1.5;
  font-size: var(--text-sm);
}

.permissions-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(200px, 1fr));
  gap: var(--space-2);
  margin-top: var(--space-2);
}

.permission-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: var(--space-3);
  background-color: var(--surfaceSecondary);
  border: 1px solid var(--divider);
  border-radius: var(--radius-sm);
  transition: background-color 0.2s;
}

.permission-item:hover {
  background-color: var(--hoverOverlay);
}

.permission-name {
  font-size: var(--text-sm);
  color: var(--textPrimary);
  flex: 1;
}

.permission-status {
  font-size: var(--text-lg);
  font-weight: var(--weight-normal);
  min-width: 1.5em;
  text-align: center;
}

.permission-status.enabled {
  color: var(--successText);
}

.permission-status.disabled {
  color: var(--dangerText);
}

/* Responsive adjustments */
@media (width <= 768px) {
  .permissions-grid {
    grid-template-columns: 1fr;
  }
  .info-item {
    flex-direction: column;
    align-items: flex-start;
    gap: var(--space-1);
  }
  .info-value {
    text-align: left;
  }
}
</style>
