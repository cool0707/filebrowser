<template>
  <ToggleSwitch
    class="item"
    :enforceable="profilePrefs.enforceable"
    :enforced="profilePrefs.enforcedFlag(section, field)"
    :model-value="profilePrefs.sectionBool(section, field)"
    @update:model-value="(v) => profilePrefs.setSectionBool(section, field, v)"
    @change="profilePrefs.emitSectionChange(section, field)"
    @update:enforced="(v) => profilePrefs.emitEnforced(section, field, v)"
    :disabled="valueDisabled"
    :enforcement-disabled="enforcementDisabled"
    :enforcement-locked="profilePrefs.isEnforcementLocked(section, field)"
    :value-tooltip="valueTooltip"
    :name="name"
    :description="description"
  />
</template>

<script setup vapor>
import { computed, inject } from "vue";
import { useI18n } from "@/i18n/index.ts";
import ToggleSwitch from "@/components/settings/ToggleSwitch.vue";

const props = defineProps({
  section: { type: String, required: true },
  field: { type: String, required: true },
  name: { type: String, required: true },
  description: { type: String, default: "" },
});

const { t } = useI18n();
const profilePrefs = inject("profilePrefs");

const valueDisabled = computed(() => profilePrefs.valueDisabled(props.section, props.field));
const enforcementDisabled = computed(() => profilePrefs.enforcementDisabled(props.section, props.field));

const valueTooltip = computed(() => {
  if (profilePrefs.isConfigLocked(props.section, props.field)) {
    return t("settings.lockedFromConfig");
  }
  if (
    valueDisabled.value
    && profilePrefs.isEnforcementLocked(props.section, props.field)
  ) {
    return t("profileSettings.enforcedByAdmin");
  }
  return "";
});
</script>
