import type { MediaItem } from '../api/types';

export type SearchKind = 'all' | 'movie' | 'series' | 'person';

const HISTORY_KEY = 'emby.search.history';

function readStoredHistory(): string[] {
  if (typeof localStorage === 'undefined') return [];
  try {
    const raw: unknown = JSON.parse(localStorage.getItem(HISTORY_KEY) ?? '[]');
    return Array.isArray(raw) ? raw.filter((s): s is string => typeof s === 'string').slice(0, 20) : [];
  } catch {
    return [];
  }
}

class SearchStore {
  query = $state('');
  scope = $state('');
  filter = $state<SearchKind>('all');
  selectedPerson = $state<{ item: MediaItem; query: string } | null>(null);
  history = $state<string[]>(readStoredHistory());

  private persistHistory(items: string[]) {
    this.history = items;
    if (typeof localStorage === 'undefined') return;
    try {
      localStorage.setItem(HISTORY_KEY, JSON.stringify(items));
    } catch {
      /* Session-only history when storage is unavailable. */
    }
  }

  addHistory(query: string) {
    const value = query.trim();
    if (!value) return;
    this.persistHistory([value, ...this.history.filter((s) => s !== value)].slice(0, 20));
  }

  removeHistory(query: string) {
    this.persistHistory(this.history.filter((s) => s !== query));
  }

  clearHistory() {
    this.persistHistory([]);
  }

  setPerson(item: MediaItem, query: string) {
    this.selectedPerson = { item, query };
  }

  clearPerson() {
    this.selectedPerson = null;
  }
}

export const searchStore = new SearchStore();
