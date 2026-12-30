import type { Memo, MemoContent } from "@/utils/memo.ts";
import { usesMemoImage } from "@/utils/memo.ts";

/** What is saved: the whole text, but only the images the server does not have yet */
export interface MemoSaveBody extends MemoContent {
  revision: string;
  /** Images to drop from the file */
  remove: string[];
}

export type MemoSaveStatus = "saved" | "dirty" | "saving" | "error" | "conflict";

export interface MemoSaverOptions {
  memo: Memo;
  send: (body: MemoSaveBody, images: Map<string, Blob>) => Promise<{ revision: string }>;
  /** Loads the memo as it is on the server */
  load: () => Promise<Memo>;
  onStatus: (status: MemoSaveStatus, error?: unknown) => void;
}

/** Pause in typing before it is saved */
export const SAVE_DELAY = 1500;
/** Until the next try after the server could not be reached */
export const RETRY_DELAY = 10000;

const OWN_IMAGE = /^img-\d{8}-[0-9a-f]{8}\.\w+$/;

const contentOf = ({ text, hidden, color }: MemoContent): MemoContent => ({ text, hidden, color });
const sameContent = (a: MemoContent, b: MemoContent) =>
  a.text === b.text && a.hidden === b.hidden && a.color === b.color;

/** Saves a memo while it is edited: one request at a time, and never over someone else's change. */
export function createMemoSaver({ memo, send, load, onStatus }: MemoSaverOptions) {
  let saved = contentOf(memo);
  let current = saved;
  let revision = memo.revision;
  // Images deleted from the text while editing stay in the file, so that undo brings them back.
  // They go with the first save after opening the memo again.
  let remove = memo.assets
    .map((asset) => asset.name)
    .filter((name) => OWN_IMAGE.test(name) && !usesMemoImage(memo.text, name));
  const images = new Map<string, Blob>();
  let theirs: Memo | null = null;
  let timer: ReturnType<typeof setTimeout> | undefined;
  let running: Promise<boolean> | null = null;
  let disposed = false;

  function report(status: MemoSaveStatus, error?: unknown) {
    if (!disposed) onStatus(status, error);
  }

  function schedule(delay: number) {
    clearTimeout(timer);
    if (!disposed) timer = setTimeout(() => void flush(), delay);
  }

  function markSaved(content: MemoContent, newRevision: string, sent: Iterable<string>) {
    saved = content;
    revision = newRevision;
    remove = [];
    for (const name of sent) images.delete(name);
  }

  /** The server has another version than the one our change is based on */
  async function compare(content: MemoContent, sent: Map<string, Blob>): Promise<boolean> {
    const remote = await load();
    if (sameContent(remote, content)) {
      // Our own save, whose answer got lost
      markSaved(content, remote.revision, sent.keys());
      return true;
    }
    if (sameContent(remote, saved) && remote.revision !== revision) {
      // Something else in the file changed; the next try is based on it
      revision = remote.revision;
      return true;
    }
    theirs = remote;
    report("conflict");
    return false;
  }

  async function saveOnce(): Promise<boolean> {
    const content = current;
    const sent = new Map([...images].filter(([name]) => usesMemoImage(content.text, name)));
    report("saving");
    try {
      try {
        const result = await send({ ...content, revision, remove }, sent);
        markSaved(content, result.revision, sent.keys());
        return true;
      } catch (error) {
        if ((error as { status?: number }).status !== 409) throw error;
        return await compare(content, sent);
      }
    } catch (error) {
      const status = (error as { status?: number }).status;
      report("error", error);
      // Trying again does not help when the server refuses the change
      if (!status || (status >= 500 && status !== 507)) schedule(RETRY_DELAY);
      return false;
    }
  }

  async function saveAll(): Promise<boolean> {
    while (!sameContent(saved, current)) {
      if (!(await saveOnce())) return false;
    }
    report("saved");
    return true;
  }

  /** Saves now what is not saved yet. False when it could not be saved. */
  function flush(): Promise<boolean> {
    clearTimeout(timer);
    if (theirs) return Promise.resolve(false);
    running ??= saveAll().finally(() => {
      running = null;
    });
    return running;
  }

  return {
    flush,
    update(content: MemoContent) {
      current = contentOf(content);
      if (theirs) return;
      if (!running) report(sameContent(saved, current) ? "saved" : "dirty");
      schedule(SAVE_DELAY);
    },
    addImage(name: string, image: Blob) {
      images.set(name, image);
    },
    isSaved: () => sameContent(saved, current),
    /** Ends a conflict with our version */
    keepMine(): Promise<boolean> {
      if (theirs) {
        saved = contentOf(theirs);
        revision = theirs.revision;
        theirs = null;
      }
      return flush();
    },
    /** Ends a conflict with the version of the server, which is returned */
    takeTheirs(): Memo | null {
      const memoOfServer = theirs;
      if (memoOfServer) {
        current = contentOf(memoOfServer);
        markSaved(current, memoOfServer.revision, []);
        theirs = null;
        report("saved");
      }
      return memoOfServer;
    },
    dispose() {
      disposed = true;
      clearTimeout(timer);
    },
  };
}
