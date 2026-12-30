import { mutations } from "@/store/index.ts";
import { notify } from "@/notify/index.ts";
import i18n from "@/i18n/index.ts";

const IMAGE_EXTENSIONS: Record<string, string> = {
  "image/jpeg": "jpg",
  "image/svg+xml": "svg",
};

function pad(value: number): string {
  return String(value).padStart(2, "0");
}

/** "clipboard_20261228-122320.txt"; `index` keeps the files of one paste apart */
export function clipboardFileName(type: string, date = new Date(), index = 0): string {
  const stamp =
    `${date.getFullYear()}${pad(date.getMonth() + 1)}${pad(date.getDate())}` +
    `-${pad(date.getHours())}${pad(date.getMinutes())}${pad(date.getSeconds())}`;
  let ext = "txt";
  if (type === "text/html") {
    ext = "html";
  } else if (type.startsWith("image/")) {
    ext = IMAGE_EXTENSIONS[type] ?? type.slice("image/".length);
  }
  return `clipboard_${stamp}${index > 0 ? `_${index + 1}` : ""}.${ext}`;
}

export function clipboardBlobsToFiles(blobs: Blob[], date = new Date()): File[] {
  return blobs.map((blob, index) => {
    const type = blob.type.split(";")[0] || "text/plain";
    return new File([blob], clipboardFileName(type, date, index), { type, lastModified: date.getTime() });
  });
}

async function readItem(item: ClipboardItem): Promise<Blob | null> {
  // Plain text goes first: office apps also offer a picture of the copied text.
  if (item.types.includes("text/plain")) {
    const text = await item.getType("text/plain");
    if ((await text.text()).trim() !== "") return text;
  }
  const type = item.types.find((name) => name.startsWith("image/")) ?? item.types.find((name) => name === "text/html");
  if (!type) return null;
  const blob = await item.getType(type);
  return blob.size > 0 ? blob : null;
}

/**
 * Text and images of the OS clipboard as new files, or null when the browser does not let us
 * read it (no HTTPS, permission refused, unsupported). Must be called from a user gesture.
 */
export async function readClipboardFiles(): Promise<File[] | null> {
  // Undefined on plain http:// pages, whatever the DOM types say
  const clipboard = navigator.clipboard as Partial<Clipboard> | undefined;
  try {
    if (clipboard?.read) {
      const items = await clipboard.read();
      const blobs = await Promise.all(items.map(readItem));
      return clipboardBlobsToFiles(blobs.filter((blob) => blob !== null));
    }
    if (clipboard?.readText) {
      const text = await clipboard.readText();
      return text.trim() === "" ? [] : clipboardBlobsToFiles([new Blob([text], { type: "text/plain" })]);
    }
  } catch (err) {
    console.warn("Could not read the clipboard:", err);
  }
  return null;
}

/**
 * Files to save from the clipboard. Asks the user to paste by hand when the browser does not
 * allow reading it; resolves to an empty list when there is nothing to save.
 * `help` replaces the text of that prompt.
 */
export async function getClipboardFiles(help?: string): Promise<File[]> {
  const files = await readClipboardFiles();
  if (files === null) {
    return new Promise((resolve) => {
      mutations.showPrompt({
        name: "ClipboardPaste",
        props: help ? { help } : {},
        confirm: (pasted: File[]) => resolve(pasted),
        cancel: () => resolve([]),
      });
    });
  }
  if (files.length === 0) {
    notify.showInfoToast(i18n.global.t("prompts.clipboardEmpty"));
  }
  return files;
}
