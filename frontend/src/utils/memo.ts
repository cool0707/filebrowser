/** Memos: a Markdown text with its images in one .textpack file. Keep in step with backend/internal/memo. */
export const MEMO_MIME_TYPE = "application/x-textpack";
export const MEMO_EXTENSION = ".textpack";

export const MEMO_COLORS = ["", "red", "orange", "yellow", "green", "blue", "violet"] as const;

export interface MemoContent {
  text: string;
  /** Leaves the text out of file lists */
  hidden: boolean;
  color: string;
}

export interface Memo extends MemoContent {
  assets: { name: string; size: number }[];
  revision: string;
}

export function isMemoType(type: string | null | undefined): boolean {
  return type === MEMO_MIME_TYPE;
}

/** The background of a memo, undefined for the normal one */
export function memoColorValue(color: string | undefined): string | undefined {
  if (!color || !(MEMO_COLORS as readonly string[]).includes(color)) return undefined;
  return color === "blue" ? "var(--blue)" : `var(--icon-${color})`;
}

const pad = (value: number) => String(value).padStart(2, "0");

/** "Memo 2026-12-30 1032.textpack": the name until the memo has a first line to be named after */
export function newMemoName(prefix: string, date = new Date()): string {
  const day = `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}`;
  return `${prefix} ${day} ${pad(date.getHours())}${pad(date.getMinutes())}${MEMO_EXTENSION}`;
}

/** Adds " (1)", " (2)"... in front of the extension */
export function numberedMemoName(name: string, counter: number): string {
  return counter === 0 ? name : `${name.slice(0, -MEMO_EXTENSION.length)} (${counter})${MEMO_EXTENSION}`;
}

const IMAGE = /!\[[^\]]*\]\([^)]*\)/g;

/** The text as shown on a card: lines without Markdown signs, images and empty lines at the start */
export function memoPlainText(text: string): string {
  return text
    .replace(IMAGE, "")
    .replace(/^[ \t]*[-*+] \[ \] /gm, "☐ ")
    .replace(/^[ \t]*[-*+] \[[xX]\] /gm, "☑ ")
    .replace(/^[ \t]*[*+-] /gm, "• ")
    .replace(/^#{1,6} +/gm, "")
    .replace(/^> ?/gm, "")
    .replace(/\[([^\]]+)\]\([^)]*\)/g, "$1")
    .replace(/(\*\*|~~|`)(\S(?:.*?\S)?)\1/g, "$2")
    .replace(/\n{3,}/g, "\n\n")
    .trim();
}

const MAX_TITLE_LENGTH = 40;

/** File name made of the first line, "" when there is no usable one */
export function memoNameFromText(text: string): string {
  const line = memoPlainText(text).split("\n")[0] ?? "";
  const title = [...line.replace(/^[☐☑•] /u, "")
    // Not allowed in names on some systems
    // biome-ignore lint/suspicious/noControlCharactersInRegex: control characters are what is removed
    .replace(/[\\/:*?"<>|\u0000-\u001f\u007f]/g, " ")
    .replace(/\s+/g, " ")]
    .slice(0, MAX_TITLE_LENGTH)
    .join("")
    .replace(/^[. ]+|[. ]+$/g, "");
  return title === "" ? "" : `${title}${MEMO_EXTENSION}`;
}

const IMAGE_EXTENSIONS: Record<string, string> = {
  "image/png": "png",
  "image/jpeg": "jpg",
  "image/gif": "gif",
  "image/webp": "webp",
};

/** Unique name for a new image, null for types a memo cannot hold */
export function memoImageName(type: string, date = new Date()): string | null {
  const extension = IMAGE_EXTENSIONS[type];
  if (!extension) return null;
  const random = crypto.getRandomValues(new Uint32Array(1))[0] as number;
  const day = `${date.getFullYear()}${pad(date.getMonth() + 1)}${pad(date.getDate())}`;
  return `img-${day}-${random.toString(16).padStart(8, "0")}.${extension}`;
}

/** Name of the image an address in the text points to, null when it is outside of the memo */
export function memoAssetName(href: string): string | null {
  if (!href.startsWith("assets/")) return null;
  const name = href.slice("assets/".length);
  try {
    return decodeURIComponent(name);
  } catch {
    return name;
  }
}

/** Whether the text shows an image of the memo */
export function usesMemoImage(text: string, name: string): boolean {
  return text.includes(`assets/${name}`) || text.includes(`assets/${encodeURI(name)}`);
}

/** The text without an image of the memo. A line that held nothing else goes as well. */
export function removeMemoImage(text: string, name: string): string {
  const shows = (part: string) => {
    const address = /\]\(\s*(?:<([^>]*)>|(\S+?))(?:\s[^)]*)?\)$/.exec(part);
    return memoAssetName(address?.[1] ?? address?.[2] ?? "") === name;
  };
  return text
    .split("\n")
    .flatMap((line) => {
      const rest = line.replace(IMAGE, (part) => (shows(part) ? "" : part));
      return rest !== line && rest.trim() === "" ? [] : [rest];
    })
    .join("\n");
}

/**
 * The memo that was just created here. Its editor names it after the first line on leaving, or
 * deletes it when nothing was written.
 */
let freshMemo: { source: string; path: string } | null = null;

export function setFreshMemo(source: string, path: string): void {
  freshMemo = { source, path };
}

export function takeFreshMemo(source: string, path: string): boolean {
  const found = freshMemo?.source === source && freshMemo.path === path;
  freshMemo = null;
  return found;
}
