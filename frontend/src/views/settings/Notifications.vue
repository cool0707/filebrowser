<template>
  <div class="notifications-view">
    <div class="card-content app-notifications-settings">
      <p v-if="!notificationsSupported" class="settings-hint">
        {{ $t("notifications.appUnsupported") }}
      </p>
      <div class="settings-items">
        <ToggleSwitch
          v-if="notificationsSupported"
          class="item"
          v-model="appNotificationsEnabled"
          @change="onAppNotificationsChange"
          :name="$t('notifications.appEnabled')"
          :description="$t('notifications.appEnabledDescription')"
        />
        <ToggleSwitch
          v-if="isAdmin"
          class="item"
          :model-value="!!user.disableUpdateNotifications"
          @update:model-value="setUpdateNoticeDisabled"
          :name="$t('profileSettings.disableUpdateNotifications')"
        />
      </div>
    </div>

    <div class="notifications-history">
      <p class="notifications-description">{{ $t("notifications.description") }}</p>
      <div v-if="sortedNotifications.length > 0" class="header-actions">
        <button
          type="button"
          @click="clearHistory"
          class="button button--flat button--red clear-button"
        >
          <i class="material-symbols">delete_sweep</i>
          {{ $t("notifications.clearAll") }}
        </button>
        <span class="notification-count">
          {{ formatNotificationCount(sortedNotifications.length) }}
        </span>
      </div>

      <div v-if="sortedNotifications.length === 0" class="empty-state">
        <i class="material-symbols empty-icon">notifications_none</i>
        <p>{{ $t("notifications.empty") }}</p>
      </div>

      <div v-else class="notifications-scroll-container">
        <div class="notifications-list">
          <div v-for="notification in sortedNotifications" :key="notification.id" class="notification-wrapper">
            <div :class="['notification-item', notification.type]">
              <div class="notification-content-wrapper">
                <div class="notification-header">
                  <i v-if="notification.icon" class="material-symbols notification-icon">
                    {{ notification.icon }}
                  </i>
                  <div class="notification-message">{{ notification.message }}</div>
                </div>
                <div v-if="notification.buttons && notification.buttons.length > 0" class="notification-buttons">
                  <button
                    type="button"
                    v-for="(button, btnIndex) in notification.buttons"
                    :key="btnIndex"
                    :class="['button', button.className]"
                    @click="handleButtonClick(button)"
                    :aria-label="button.label"
                    :title="button.label"
                  >
                    {{ button.label }}
                  </button>
                </div>
              </div>
            </div>

            <div class="notification-metadata">
              <span class="notification-time">{{ formatTimestamp(notification.timestamp) }}</span>
              <span class="notification-type">{{ notification.type }}</span>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script>
import { getters, mutations, state } from "@/store/index.ts";
import { fromNow } from "@/utils/moment.ts";
import { notify } from "@/notify/index.ts";
import ToggleSwitch from "@/components/settings/ToggleSwitch.vue";
import {
  formatNotificationCount,
  getNotificationPermission,
  isAppNotificationsEnabled,
  isNotificationSupported,
  requestNotificationPermission,
  setAppNotificationsEnabled,
} from "@/utils/appNotifications.js";
import { restoreNotificationButtonAction } from "@/utils/notificationActions.js";

export default {
  name: "Notifications",
  components: {
    ToggleSwitch,
  },
  data() {
    return {
      appNotificationsEnabled: isAppNotificationsEnabled(),
      notificationPermission: getNotificationPermission(),
    };
  },
  computed: {
    user: () => state.user,
    isAdmin: () => getters.isAdmin(),
    sortedNotifications() {
      const activeNotifications = notify.getNotifications();
      return [...state.notificationHistory]
        .map((entry) => ({
          ...entry,
          buttons: notify.resolveHistoryNotificationButtons(
            entry.buttons,
            activeNotifications.find((n) => n.id === entry.id)?.buttons
          ),
        }))
        .sort((a, b) => b.timestamp - a.timestamp);
    },
    notificationsSupported() {
      return isNotificationSupported();
    },
  },
  mounted() {
    this.appNotificationsEnabled = isAppNotificationsEnabled();
    this.notificationPermission = getNotificationPermission();
  },
  methods: {
    formatNotificationCount,
    async setUpdateNoticeDisabled(disabled) {
      try {
        await mutations.updateCurrentUser({ disableUpdateNotifications: disabled });
        notify.showSuccessToast(this.$t("settings.settingsUpdated"));
      } catch (e) {
        notify.showError(e?.message || e);
      }
    },
    formatTimestamp(timestamp) {
      return fromNow(timestamp, state.user.locale);
    },
    handleButtonClick(button) {
      const action = button._action || restoreNotificationButtonAction(button);
      if (typeof action === "function") {
        action();
      }
    },
    clearHistory() {
      state.notificationHistory = [];
      try {
        sessionStorage.removeItem("notificationHistory");
      } catch (error) {
        console.error("Failed to clear notification history:", error);
      }
    },
    async requestPermission() {
      this.notificationPermission = await requestNotificationPermission();
      if (this.notificationPermission === "granted") {
        notify.showSuccessToast(this.$t("notifications.permissionGranted"));
      } else if (this.notificationPermission === "denied") {
        notify.showError(this.$t("notifications.permissionDeniedHelp"));
      }
    },
    async onAppNotificationsChange() {
      if (this.appNotificationsEnabled && this.notificationPermission !== "granted") {
        await this.requestPermission();
        if (this.notificationPermission !== "granted") {
          this.appNotificationsEnabled = false;
        }
      }
      setAppNotificationsEnabled(this.appNotificationsEnabled);
    },
  },
};
</script>

<style scoped>
.notifications-view {
  max-width: 60em;
  margin: 0 auto;
  padding: 0;
}

.card-title h2 {
  font-size: var(--text-2xl);
  font-weight: var(--weight-bold);
  margin-bottom: var(--space-4);
}

.app-notifications-settings {
  margin-bottom: var(--space-6);
}

.settings-hint {
  margin: 0;
  padding: 0 var(--space-4) var(--space-2);
  opacity: 0.85;
  font-size: var(--text-base);
  color: var(--textSecondary);
}

.item {
  padding: var(--space-4);
}

.notifications-history {
  margin-top: var(--space-2);
  padding: 0 var(--space-4);
}

.notifications-description {
  color: var(--textSecondary);
  margin: 0 0 var(--space-4);
}

.header-actions {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  gap: var(--space-2);
  flex-shrink: 0;
  margin-bottom: var(--space-4);
}

.empty-icon {
  font-size: var(--symbol-2xl);
  opacity: 0.5;
  margin-bottom: var(--space-2);
}

.notifications-scroll-container {
  flex: 1;
  overflow-y: auto;
  max-height: calc(100vh - 20em);
  padding-right: var(--space-2);
}

.notifications-list {
  display: flex;
  flex-direction: column;
  gap: var(--space-4);
}

.notification-wrapper {
  display: flex;
  flex-direction: column;
  gap: var(--space-2);
  width: 100%;
}

.notification-item {
  border-radius: var(--radius-md);
  color: var(--onColor);
  position: relative;
  width: 100%;
  height: auto;
  display: flex;
  padding: var(--space-2);
  align-items: center;
  z-index: 7;
}

.notification-message {
  color: var(--onColor);
  padding: var(--space-4);
  flex: 1;
  overflow-wrap: break-word;
  user-select: text;
  cursor: text;
}

.notification-metadata {
  display: flex;
  gap: var(--space-4);
  align-items: center;
  padding: var(--space-2) var(--space-4);
  font-size: var(--text-sm);
  color: var(--textSecondary);
  user-select: text;
  cursor: text;
}

.notification-time,
.notification-type {
  color: var(--textSecondary);
  user-select: text;
  cursor: text;
}

.notification-type {
  text-transform: uppercase;
  font-weight: var(--weight-normal);
}

.clear-button {
  display: flex;
  align-items: center;
  gap: var(--space-2);
}

.notification-count {
  color: var(--textSecondary);
  font-size: var(--text-sm);
}

@media (width <= 768px) {
  .notifications-view {
    padding: 0;
  }
  .header-actions {
    align-items: stretch;
  }
  .notification-item {
    padding: var(--space-3);
  }
  .notification-metadata {
    flex-direction: column;
    align-items: flex-start;
    gap: var(--space-1);
  }
  .clear-button {
    width: 100%;
    justify-content: center;
  }
  .notification-count {
    text-align: center;
    width: 100%;
  }
}
</style>
