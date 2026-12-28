<template>
  <div class="notifications-view">
    <div class="card-content app-notifications-settings">
      <p v-if="!notificationsSupported" class="settings-hint">
        {{ t("notifications.appUnsupported") }}
      </p>
      <div class="settings-items">
        <ToggleSwitch
          v-if="notificationsSupported"
          class="item"
          v-model="appNotificationsEnabled"
          @change="onAppNotificationsChange"
          :name="t('notifications.appEnabled')"
          :description="t('notifications.appEnabledDescription')"
        />
        <ToggleSwitch
          v-if="isAdmin"
          class="item"
          :model-value="!!user.disableUpdateNotifications"
          @update:model-value="setUpdateNoticeDisabled"
          :name="t('profileSettings.disableUpdateNotifications')"
        />
      </div>
    </div>

    <div class="notifications-history">
      <p class="notifications-description">{{ t("notifications.description") }}</p>
      <div v-if="sortedNotifications.length > 0" class="header-actions">
        <button
          type="button"
          @click="clearHistory"
          class="button button--outline button--red clear-button"
        >
          <i class="material-symbols">delete_sweep</i>
          {{ t("notifications.clearAll") }}
        </button>
        <span class="notification-count">
          {{ formatNotificationCount(sortedNotifications.length) }}
        </span>
      </div>

      <EmptyState v-if="sortedNotifications.length === 0" icon="notifications_none" :text="t('notifications.empty')" />

      <div v-else class="notifications-scroll-container">
        <div class="notifications-list">
          <div v-for="notification in sortedNotifications" :key="notification.id" class="notification-wrapper">
            <div :class="['notification-item', notification.type]">
              <NotificationContent :notification="notification" @action="handleButtonClick" />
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

<script setup vapor>
import { computed, onMounted, ref } from "vue";
import { useI18n } from "@/i18n/index.ts";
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
import EmptyState from "@/components/EmptyState.vue";
import NotificationContent from "@/components/NotificationContent.vue";

const { t } = useI18n();

const appNotificationsEnabled = ref(isAppNotificationsEnabled());
const notificationPermission = ref(getNotificationPermission());

const user = computed(() => state.user);
const isAdmin = computed(() => getters.isAdmin());

const sortedNotifications = computed(() => {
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
});

const notificationsSupported = computed(() => isNotificationSupported());

async function setUpdateNoticeDisabled(disabled) {
  try {
    await mutations.updateCurrentUser({ disableUpdateNotifications: disabled });
    notify.showSuccessToast(t("settings.settingsUpdated"));
  } catch (e) {
    notify.showError(e?.message || e);
  }
}

function formatTimestamp(timestamp) {
  return fromNow(timestamp, state.user.locale);
}

function handleButtonClick(button) {
  const action = button._action || restoreNotificationButtonAction(button);
  if (typeof action === "function") {
    action();
  }
}

function clearHistory() {
  state.notificationHistory = [];
  try {
    sessionStorage.removeItem("notificationHistory");
  } catch (error) {
    console.error("Failed to clear notification history:", error);
  }
}

async function requestPermission() {
  notificationPermission.value = await requestNotificationPermission();
  if (notificationPermission.value === "granted") {
    notify.showSuccessToast(t("notifications.permissionGranted"));
  } else if (notificationPermission.value === "denied") {
    notify.showError(t("notifications.permissionDeniedHelp"));
  }
}

async function onAppNotificationsChange() {
  if (appNotificationsEnabled.value && notificationPermission.value !== "granted") {
    await requestPermission();
    if (notificationPermission.value !== "granted") {
      appNotificationsEnabled.value = false;
    }
  }
  setAppNotificationsEnabled(appNotificationsEnabled.value);
}

onMounted(() => {
  appNotificationsEnabled.value = isAppNotificationsEnabled();
  notificationPermission.value = getNotificationPermission();
});
</script>

<style scoped>
.notifications-view {
  max-width: 60em;
  margin: 0 auto;
  padding: 0;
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
