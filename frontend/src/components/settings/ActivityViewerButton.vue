<template>
  <SettingsButton
    :name="name || t('tools.activityViewer.viewActivity')"
    :description="description"
    :disabled="disabled"
    @activate="openActivityViewer"
  />
</template>

<script setup vapor>
import { useI18n } from "@/i18n/index.ts";
import SettingsButton from "@/components/settings/SettingsButton.vue";
import { navigateActivityViewerHref } from "@/utils/activityViewerLink.js";

const props = defineProps({
  href: {
    type: String,
    required: true,
  },
  name: {
    type: String,
    default: "",
  },
  description: {
    type: String,
    default: "",
  },
  disabled: {
    type: Boolean,
    default: false,
  },
});

const { t } = useI18n();

function openActivityViewer() {
  navigateActivityViewerHref(props.href);
}
</script>
