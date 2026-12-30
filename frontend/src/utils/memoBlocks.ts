import { memoAssetName } from "@/utils/memo.ts";

/** A part of a memo's text, from `start` up to `end` */
export interface MemoBlock {
  /** Name of the image, or null for text */
  image: string | null;
  start: number;
  end: number;
}

const IMAGE_LINE = /^!\[[^\]]*\]\(\s*(?:<([^>]*)>|(\S+?))(?:\s[^)]*)?\)\s*$/;
const FENCE = /^ {0,3}(`{3,}|~{3,})/;

/**
 * Splits a memo at the images that have a line of their own. There is a text block before and
 * after every image, though it may be empty. Blank lines next to an image are in no block.
 */
export function splitMemo(text: string): MemoBlock[] {
  const images: MemoBlock[] = [];
  let fence = "";
  let start = 0;
  for (const line of text.split("\n")) {
    const mark = FENCE.exec(line)?.[1];
    if (fence !== "") {
      if (mark?.startsWith(fence) && line.trim() === mark) fence = "";
    } else if (mark) {
      fence = mark;
    } else {
      const address = IMAGE_LINE.exec(line);
      const image = address && memoAssetName(address[1] ?? address[2] ?? "");
      if (image) images.push({ image, start, end: start + line.trimEnd().length });
    }
    start += line.length + 1;
  }

  const blocks: MemoBlock[] = [];
  let from = 0;
  for (let i = 0; i <= images.length; i++) {
    const image = images[i];
    let textStart = from;
    let textEnd = image ? image.start : text.length;
    const part = text.slice(textStart, textEnd);
    if (part.trim() === "" && images.length > 0) {
      textEnd = textStart;
    } else {
      if (i > 0) textStart += /^(?:[ \t\r]*\n)*/.exec(part)?.[0].length ?? 0;
      if (image) textEnd -= part.length - part.trimEnd().length;
    }
    blocks.push({ image: null, start: textStart, end: textEnd });
    if (image) {
      blocks.push(image);
      from = image.end;
    }
  }
  return blocks;
}

/** Puts a text between the images around it, or the start and end of the memo ("") */
export function joinMemo(before: string, value: string, after: string): string {
  if (value === "") {
    if (before && after) return `${before}\n\n${after}`;
    return before ? `${before}\n` : after;
  }
  return `${before && `${before}\n\n`}${value}${after && `\n\n${after}`}`;
}

/** Adds an image at a position, on a line of its own. `end` is where the image ends. */
export function insertMemoImage(text: string, position: number, name: string): { text: string; end: number } {
  // Never into the address of another image
  const inside = splitMemo(text).find((block) => block.image !== null && block.start < position && position < block.end);
  const at = inside ? inside.end : position;
  const left = text.slice(0, at).trimEnd();
  const right = text.slice(at).replace(/^(?:[ \t\r]*\n)+/, "");
  const head = `${left && `${left}\n\n`}![](assets/${name})`;
  return { text: right.trim() === "" ? `${head}\n` : `${head}\n\n${right}`, end: head.length };
}
