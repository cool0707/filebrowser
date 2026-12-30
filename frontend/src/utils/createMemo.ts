import { createMemo } from "@/api/memo.ts";
import i18n from "@/i18n/index.ts";
import { notify } from "@/notify/index.ts";
import { getters, state } from "@/store/index.ts";
import { newMemoName, numberedMemoName, setFreshMemo } from "@/utils/memo.ts";
import { goToItem, joinPath } from "@/utils/url.js";

const NAME_ATTEMPTS = 20;
let creating = false;

/** Creates an empty memo in a folder and opens it. It gets its real name when it is closed. */
export async function createMemoIn(folder: string, folderSource: string | undefined): Promise<void> {
  if (creating) return;
  creating = true;
  const isShare = getters.isShare();
  const source = (isShare ? state.shareInfo?.hash : folderSource) ?? "";
  const name = newMemoName(i18n.global.t("memo.title"));
  try {
    for (let attempt = 0; ; attempt++) {
      const path = joinPath(folder, numberedMemoName(name, attempt));
      try {
        await createMemo(source, path, { text: "", hidden: false, color: "" });
      } catch (error) {
        if ((error as { status?: number }).status === 409 && attempt < NAME_ATTEMPTS) continue;
        throw error;
      }
      setFreshMemo(source, path);
      goToItem(source, path, null, false, isShare);
      return;
    }
  } catch (error) {
    notify.showError(error);
  } finally {
    creating = false;
  }
}
