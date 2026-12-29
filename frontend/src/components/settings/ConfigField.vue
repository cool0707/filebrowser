<template>
  <div class="config-field" :class="{ 'config-field--wide': wide }">
    <ToggleSwitch v-if="field.kind === 'bool' && !envText" class="item" :name="name" :description="help"
      :disabled="locked" :model-value="value === undefined ? field.default === true : value === true"
      @update:model-value="value = $event" />

    <template v-else>
      <div v-if="!hideName" class="config-field__name">
        <label :for="inputId">{{ name }}</label>
        <HelpTooltipIcon :text="help" />
      </div>

      <div v-if="field.kind === 'section'" class="config-field__nested">
        <ConfigField v-for="child in field.fields" :key="child.key" :field="child" :path="`${path}.${child.key}`"
          :disabled="disabled" :model-value="part(value, child.key)"
          @update:model-value="value = withPart(value, child.key, $event)" />
      </div>

      <div v-else-if="field.kind === 'items' || field.kind === 'map'" class="config-field__nested">
        <div v-for="(entry, index) in entries" :key="index" class="config-field__entry">
          <input v-if="field.kind === 'map'" class="input" type="text" :value="entry[0]" :disabled="locked"
            :aria-label="t('general.name', { suffix: '' })" :placeholder="t('general.name', { suffix: '' })"
            @change="renameEntry(index, inputText($event))" />
          <ConfigField v-for="child in field.fields" :key="child.key" :field="child" :path="`${path}.${child.key}`"
            :disabled="disabled" :model-value="part(entry[1], child.key)"
            @update:model-value="changeEntry(index, withPart(entry[1], child.key, $event) ?? {})" />
          <button type="button" class="button button--outline" :disabled="locked" @click="removeEntry(index)">
            {{ t("general.remove", { suffix: "" }) }}
          </button>
        </div>
        <button type="button" class="button button--outline" :disabled="locked" @click="addEntry">
          {{ t("general.add", { suffix: "" }) }}
        </button>
      </div>

      <textarea v-else-if="field.kind === 'list' || field.kind === 'ints'" :id="inputId" class="input" rows="2"
        :value="lines" :disabled="locked" :placeholder="t('settings.configOnePerLine')"
        @change="changeLines(inputText($event))"></textarea>

      <ExpandDropdown v-else-if="field.options && !envText" :input-id="inputId" :options="options" :disabled="locked"
        :allow-multiple="field.multiple" :aria-label="name" :model-value="selected"
        :default-placeholder-if-empty="t('general.default', { suffix: '' })" @update:model-value="changeSelected" />

      <div v-else class="config-field__input">
        <input :id="inputId" class="input" :type="inputType" :value="field.secret && isMasked ? '' : (value ?? '')"
          :disabled="locked" :placeholder="placeholder" :autocomplete="field.secret ? 'new-password' : 'off'"
          @change="changeText(inputText($event))" />
        <button v-if="field.secret && value !== undefined && !locked" type="button" class="button button--outline"
          @click="value = undefined">
          {{ t("general.remove", { suffix: "" }) }}
        </button>
      </div>
    </template>

    <p v-if="field.env" class="config-field__note">{{ t("settings.configFromEnv", { name: field.env }) }}</p>
    <p v-else-if="showRestart && !field.live" class="config-field__note">{{ t("settings.configRestartNeeded") }}</p>
  </div>
</template>

<script setup vapor lang="ts">
import { computed, useId } from "vue";
import HelpTooltipIcon from "@/components/HelpTooltipIcon.vue";
import ExpandDropdown from "@/components/settings/ExpandDropdown.vue";
import ToggleSwitch from "@/components/settings/ToggleSwitch.vue";
import { useI18n } from "@/i18n/index.ts";
import {
  type ConfigField,
  type ConfigValues,
  configHelp,
  configName,
  isConfigObject,
  isEnvReference,
  withValue,
} from "@/utils/serverConfig.ts";

/** The value in the config file. undefined leaves the setting out, so its default applies. */
const value = defineModel<unknown>();
const props = withDefaults(
  defineProps<{
    field: ConfigField;
    path: string;
    disabled?: boolean;
    /** Say that a change needs a restart */
    showRestart?: boolean;
    /** The name is already the title around the field */
    hideName?: boolean;
  }>(),
  { disabled: false, showRestart: false, hideName: false },
);

/** The server sends this in place of a secret */
const MASK = "**hidden**";

const { t } = useI18n();
const inputId = useId();

const name = computed(() => configName(props));
const help = computed(() => configHelp(props));
const locked = computed(() => props.disabled || !!props.field.env);
const envText = computed(() => !props.field.secret && isEnvReference(value.value));
const isMasked = computed(() => value.value === MASK);
const wide = computed(() => ["section", "items", "map", "list", "ints"].includes(props.field.kind));

const inputType = computed(() => {
  if (props.field.secret) return "password";
  return props.field.kind === "int" && !envText.value ? "number" : "text";
});

const placeholder = computed(() => {
  if (props.field.secret) return isMasked.value ? t("settings.configSecretSet") : "";
  return String(props.field.default ?? "");
});

const inputText = (event: Event) => (event.target as HTMLInputElement | HTMLTextAreaElement).value;

function changeText(text: string) {
  const trimmed = props.field.secret ? text : text.trim();
  // An empty secret field stands for the one that is already set
  if (trimmed === "") value.value = props.field.secret ? value.value : undefined;
  else value.value = inputType.value === "number" ? Number(trimmed) : trimmed;
}

const list = computed(() => (Array.isArray(value.value) ? value.value : []));
const lines = computed(() => list.value.join("\n"));

function changeLines(text: string) {
  const entered = text.split("\n").map((line) => line.trim()).filter(Boolean);
  const numbers = props.field.kind === "ints";
  value.value = entered.length > 0 ? entered.map((line) => (numbers && /^\d+$/.test(line) ? Number(line) : line)) : undefined;
}

const selected = computed(() => {
  const text = String(value.value ?? "");
  if (!props.field.multiple) return text;
  return text.toLowerCase().split(/[|, ]+/).filter(Boolean).map((option) => (option === "warn" ? "warning" : option));
});

const options = computed(() => {
  const known = props.field.options ?? [];
  if (!props.field.multiple) {
    return [{ value: "", label: t("general.default", { suffix: "" }) }, ...known.map((option) => ({ value: option, label: option }))];
  }
  const others = [...selected.value].filter((option) => !known.includes(option));
  return [...known, ...others].map((option) => ({ value: option, label: option }));
});

function changeSelected(choice: unknown) {
  const text = Array.isArray(choice)
    ? options.value.map((option) => option.value).filter((option) => choice.includes(option)).join("|")
    : String(choice);
  value.value = text || undefined;
}

const entries = computed<[string, ConfigValues][]>(() => {
  const objects = props.field.kind === "map" ? Object.entries(isConfigObject(value.value) ? value.value : {}) : list.value.map((entry) => ["", entry] as const);
  return objects.map(([key, entry]) => [key, isConfigObject(entry) ? entry : {}]);
});

function setEntries(changed: [string, ConfigValues][]) {
  if (changed.length === 0) value.value = undefined;
  else value.value = props.field.kind === "map" ? Object.fromEntries(changed) : changed.map(([, entry]) => entry);
}

function changeEntry(index: number, entry: ConfigValues) {
  setEntries(entries.value.map((old, i) => (i === index ? [old[0], entry] : old)));
}

function renameEntry(index: number, key: string) {
  if (key && !entries.value.some((entry) => entry[0] === key)) {
    setEntries(entries.value.map((old, i) => (i === index ? [key, old[1]] : old)));
  }
}

function removeEntry(index: number) {
  setEntries(entries.value.filter((_, i) => i !== index));
}

function addEntry() {
  let key = "new";
  for (let i = 2; entries.value.some((entry) => entry[0] === key); i++) key = `new${i}`;
  setEntries([...entries.value, [key, {}]]);
}

const part = (object: unknown, key: string) => (isConfigObject(object) ? object[key] : undefined);

function withPart(object: unknown, key: string, changed: unknown): ConfigValues | undefined {
  const result = withValue(isConfigObject(object) ? object : {}, key, changed);
  return Object.keys(result).length > 0 ? result : undefined;
}
</script>

<style scoped>
.config-field {
  display: grid;
  grid-template-columns: 1fr minmax(0, 20em);
  gap: 0 var(--space-4);
  align-items: center;
  padding: var(--space-1) var(--space-2);
  text-align: start;
}

.config-field--wide {
  grid-template-columns: minmax(0, 1fr);
}

.config-field > .toggle-container,
.config-field__note {
  grid-column: 1 / -1;
}

.config-field > .toggle-container {
  width: 100%;
  padding: 0;
}

.config-field__name {
  display: flex;
  align-items: center;
}

.config-field__input {
  display: flex;
  gap: var(--space-2);
}

.config-field .input {
  width: 100%;
  margin: 0;
}

.config-field__nested {
  display: flex;
  flex-direction: column;
  gap: var(--space-2);
}

.config-field__entry {
  display: flex;
  flex-direction: column;
  padding: var(--space-2);
  border: var(--borderWidth) solid var(--divider);
  border-radius: var(--borderRadius);
}

.config-field__nested > .button,
.config-field__entry > .button {
  align-self: flex-end;
}

.config-field__note {
  margin: 0;
  color: var(--textSecondary);
  font-size: var(--text-xs);
}

@media (max-width: 600px) {
  .config-field {
    grid-template-columns: minmax(0, 1fr);
  }
}
</style>
