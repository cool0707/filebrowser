import { computed, nextTick, onMounted, shallowRef, ref } from "vue";
import i18n from "@/i18n/index.ts";
import { notify } from "@/notify/index.ts";
import { mutations } from "@/store/index.ts";

/** Loads and saves a list of defaults for all users (sidebar links, tools) in its dialog. */
export function useDefaultItems<T>(options: {
  load: () => Promise<unknown>;
  save: (data: { items: T[] }) => Promise<unknown>;
  /** Takes the known fields of one item from the server. */
  parse: (item: T) => T;
  /** Runs after saving, before the dialog closes. */
  saved?: (items: T[]) => Promise<void>;
}) {
  const items = shallowRef<T[]>([]);
  const loading = ref(true);
  const busy = ref(false);
  // The editor answers a new list with an update of its own, which is not a change by the user
  const filling = ref(true);
  const ready = computed(() => !loading.value && !busy.value && !filling.value);

  async function fill(data: unknown) {
    const list = (data as { items?: T[] } | null)?.items;
    filling.value = true;
    items.value = Array.isArray(list) ? list.map(options.parse) : [];
    await nextTick();
    filling.value = false;
  }

  function update(next: T[]) {
    if (!filling.value) items.value = next;
  }

  async function load() {
    loading.value = true;
    filling.value = true;
    try {
      const data = await options.load();
      loading.value = false;
      await fill(data);
    } catch (error) {
      notify.showError(error);
      console.error(error);
    } finally {
      loading.value = false;
      filling.value = false;
    }
  }

  async function save() {
    if (!ready.value) return;
    busy.value = true;
    try {
      await fill(await options.save({ items: items.value }));
      await options.saved?.(items.value);
      mutations.closeTopPrompt();
      notify.showSuccessToast(i18n.global.t("settings.settingsUpdated"));
    } catch (error) {
      notify.showError(error);
      console.error(error);
      await load();
    } finally {
      busy.value = false;
    }
  }

  onMounted(load);
  return { items, loading, ready, update, save };
}
