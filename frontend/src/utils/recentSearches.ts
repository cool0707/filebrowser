const MAX_ENTRIES = 10;

/** Users who share a browser do not see each other's searches */
const storageKey = (username = "") => `recentSearches:${username}`;

/** The last search terms of the user in this browser, newest first */
export function loadRecentSearches(username?: string): string[] {
  try {
    const stored: unknown = JSON.parse(localStorage.getItem(storageKey(username)) ?? "[]");
    return Array.isArray(stored) ? stored.filter((term) => typeof term === "string").slice(0, MAX_ENTRIES) : [];
  } catch {
    return [];
  }
}

function save(terms: string[], username?: string) {
  try {
    if (terms.length === 0) localStorage.removeItem(storageKey(username));
    else localStorage.setItem(storageKey(username), JSON.stringify(terms));
  } catch {
    // Without storage there is no history
  }
  return terms;
}

/** Puts the term first. Returns the new list, like the functions below. */
export function addRecentSearch(term: string, username?: string): string[] {
  const added = term.trim();
  const others = loadRecentSearches(username).filter((other) => other !== added);
  return save(added ? [added, ...others].slice(0, MAX_ENTRIES) : others, username);
}

export function removeRecentSearch(term: string, username?: string): string[] {
  return save(loadRecentSearches(username).filter((other) => other !== term), username);
}

export function clearRecentSearches(username?: string): string[] {
  return save([], username);
}
