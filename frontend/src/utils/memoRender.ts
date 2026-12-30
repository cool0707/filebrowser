import DOMPurify from "dompurify";
import { Marked } from "marked";
import { memoAssetName } from "@/utils/memo.ts";

// Line breaks are kept: a memo is not written as a document
const marked = new Marked({ gfm: true, breaks: true });

const SANITIZE_CONFIG = {
  USE_PROFILES: { html: true },
  FORBID_TAGS: ["style", "link", "meta", "base", "iframe", "object", "embed", "form", "button", "textarea", "select", "video", "audio"],
  FORBID_ATTR: ["style", "srcset", "id", "class"],
  // The default plus blob:, for images that are not saved yet
  ALLOWED_URI_REGEXP: /^(?:(?:https?|mailto|tel|blob):|[^a-z]|[a-z+.-]+(?:[^a-z+.\-:]|$))/i,
};

/** Renders the text of a memo to sanitized HTML. `imageUrl` gives the address of an image inside the memo. */
export function renderMemo(text: string, imageUrl: (name: string) => string): string {
  const tokens = marked.lexer(text);
  void marked.walkTokens(tokens, (token) => {
    if (token.type !== "image") return;
    const name = memoAssetName(token.href);
    if (name !== null) token.href = imageUrl(name);
  });
  return DOMPurify.sanitize(marked.parser(tokens), SANITIZE_CONFIG);
}
