import { onMounted, ref, type Ref } from "vue";
import { getMediaSettings } from "@/api/settings.js";
import i18n from "@/i18n/index.ts";
import { notify } from "@/notify/index.ts";
import { eventBus } from "@/store/eventBus.ts";
import { mutations } from "@/store/index.ts";
import {
  MEDIA_SETTINGS_CHANGED_EVENT,
  emptyMediaSettings,
  mergeMediaSettings,
  saveMediaSettingsPatch,
} from "@/utils/mediaSettings.js";

type MediaSettings = ReturnType<typeof mergeMediaSettings>;
type RawSettings = Awaited<ReturnType<typeof getMediaSettings>>;

/**
 * The media settings of the server in a dialog that edits one `section` of
 * them. Only that section is sent, without the paths the config file pins.
 */
export function useMediaSettings(
  section: "transcode" | "convert",
  lockedPaths: () => string[],
  onLoad?: (data: RawSettings) => void,
) {
  const media = ref(emptyMediaSettings()) as Ref<MediaSettings>;
  const loading = ref(true);
  const saving = ref(false);

  const isLocked = (path: string) => lockedPaths().includes(path);
  const lockText = () => i18n.global.t("settings.lockedFromConfig");
  const fieldTooltip = (path: string) => (isLocked(path) ? lockText() : "");

  onMounted(async () => {
    try {
      const data = await getMediaSettings();
      media.value = mergeMediaSettings(data);
      onLoad?.(data);
    } catch (error) {
      notify.showError(error);
      console.error(error);
    } finally {
      loading.value = false;
    }
  });

  async function save() {
    if (saving.value || loading.value) return;
    saving.value = true;
    try {
      const { skipped, media: saved } = await saveMediaSettingsPatch({ [section]: media.value[section] }, lockedPaths());
      if (!skipped) media.value = saved;
      void mutations.syncMediaSettings();
      notify.showSuccess(i18n.global.t("general.saved"));
      eventBus.emit(MEDIA_SETTINGS_CHANGED_EVENT);
      mutations.closeTopPrompt();
    } catch (error) {
      notify.showError(error);
      console.error(error);
    } finally {
      saving.value = false;
    }
  }

  return { media, loading, saving, isLocked, fieldTooltip, save };
}
