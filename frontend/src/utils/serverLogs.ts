export interface LogEntry {
  /** Grows with every entry, also across restarts of the server */
  id: number;
  time: string;
  level: "debug" | "info" | "warning" | "error";
  /** File and line of the code that wrote it */
  source: string;
  message: string;
  /** An access line of the HTTP server */
  request: boolean;
}

/** The least important level to show */
export type LogFilter = "debug" | "info" | "warning" | "error";

const LEVELS = ["debug", "info", "warning", "error"];
const MAX_ENTRIES = 5000;

/** Adds newer entries. A page left open keeps the newest ones only. */
export function mergeLogs(entries: LogEntry[], added: LogEntry[]): LogEntry[] {
  return [...entries, ...added].slice(-MAX_ENTRIES);
}

export function filterLogs(entries: LogEntry[], level: LogFilter, requests: boolean, search: string): LogEntry[] {
  const lowest = LEVELS.indexOf(level);
  const text = search.trim().toLowerCase();
  return entries.filter(
    (entry) =>
      LEVELS.indexOf(entry.level) >= lowest &&
      (requests || !entry.request) &&
      (!text || `${entry.source} ${entry.message}`.toLowerCase().includes(text)),
  );
}

export function logsAsText(entries: LogEntry[]): string {
  return entries.map((entry) => `${entry.time} [${entry.level.toUpperCase()}] ${entry.source} ${entry.message}\n`).join("");
}
