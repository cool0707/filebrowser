import { computed, ref, watch } from "vue";
import { resourcesApi } from "@/api/index.js";
import i18n from "@/i18n/index.ts";
import { notify } from "@/notify/index.ts";
import { getters, mutations, state } from "@/store/index.ts";
import { url } from "@/utils/index.ts";
import { goToItemNotificationButton } from "@/utils/notificationActions.js";

/** The folder to create in: a path, or a path in another source. The open folder without it. */
export type CreateBase = string | { path?: string; source?: string } | null;

const RENAME_ATTEMPTS = 100;

const isConflict = (error: unknown) => error instanceof Error && error.message === "conflict";

/**
 * Creates an empty file or folder from its dialog (`prompt` is the name of the
 * dialog), and asks what to do when the name is taken.
 */
export function useCreateItem(options: { prompt: "new-dir" | "new-file"; base: () => CreateBase; initialName?: string }) {
  const isFolder = options.prompt === "new-dir";
  const name = ref(options.initialName ?? "");
  const creating = ref(false);

  const parent = computed(() => {
    const base = options.base();
    const given = typeof base === "string" ? { path: base, source: undefined } : base;
    const openSource = state.req?.source || undefined;
    return given?.path
      ? { path: given.path, source: given.source || openSource }
      : { path: state.req?.path || "/", source: openSource };
  });

  // The question about the conflict was closed without an answer
  watch(
    () => getters.currentPromptName(),
    (_current, previous) => {
      if (previous === "replace-rename") creating.value = false;
    },
  );

  async function send(itemName: string, overwrite: boolean) {
    const path = url.joinPath(parent.value.path, itemName) + (isFolder ? "/" : "");
    const isShare = getters.isShare();
    const source = isShare ? state.shareInfo?.hash : parent.value.source;
    const post = isShare ? resourcesApi.postPublic : resourcesApi.post;
    await post(source, path, "", overwrite, undefined, {}, isFolder);

    state.pendingHighlight = { path, source };
    mutations.setReload(true);
    const { t } = i18n.global;
    notify.showSuccess(isFolder ? t("files.newFolderSuccess") : t("prompts.newFileSuccess"), {
      icon: isFolder ? "folder" : "insert_drive_file",
      buttons: [goToItemNotificationButton(t("buttons.goToItem"), source, path, isShare)],
    });
  }

  /** Adds " (1)", " (2)"... to the name until it is free. */
  async function sendRenamed() {
    for (let counter = 1; counter <= RENAME_ATTEMPTS; counter++) {
      try {
        await send(`${name.value} (${counter})`, false);
        return;
      } catch (error) {
        if (!isConflict(error)) throw error;
      }
    }
    throw new Error(`Could not find a unique name after ${RENAME_ATTEMPTS} attempts`);
  }

  function askAboutConflict() {
    mutations.showPrompt({
      name: "replace-rename",
      pinned: true,
      confirm: async (event: Event, option: string) => {
        event.preventDefault();
        try {
          if (option === "overwrite") await send(name.value, true);
          else if (option === "rename") await sendRenamed();
          else return;
          mutations.closeTopPrompt(); // the question
          mutations.closeTopPrompt(); // the dialog itself
        } catch (error) {
          console.error(error);
        } finally {
          creating.value = false;
        }
      },
    });
  }

  async function submit(event?: Event) {
    event?.preventDefault();
    if (creating.value || name.value === "") return;
    creating.value = true;
    try {
      await send(name.value, false);
      mutations.closeTopPrompt();
      creating.value = false;
    } catch (error) {
      if (isConflict(error)) {
        askAboutConflict();
        return;
      }
      creating.value = false;
      console.error(error);
    }
  }

  return { name, creating, submit };
}
