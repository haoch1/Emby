import type { AggregatedServerGroup, HomeData, LibraryFilterOptions, MediaDetail, MediaItem } from '../api/types';

interface CacheEntry<V> {
  value: V;
  storedAt: number;
}

export interface CacheLookup<V> {
  value: V;
  fresh: boolean;
}

export class BoundedCache<V> {
  private map = new Map<string, CacheEntry<V>>();
  private readonly maxEntries: number;
  private readonly ttlMs: number;

  constructor(maxEntries: number, ttlMs: number) {
    this.maxEntries = maxEntries;
    this.ttlMs = ttlMs;
  }

  peek(key: string): CacheLookup<V> | null {
    const entry = this.map.get(key);
    if (!entry) return null;
    // Refresh recency in LRU order without deleting stale values so callers can render SWR immediately.
    this.map.delete(key);
    this.map.set(key, entry);
    return {
      value: entry.value,
      fresh: Date.now() - entry.storedAt <= this.ttlMs,
    };
  }

  get(key: string): CacheLookup<V> | null {
    return this.peek(key);
  }

  set(key: string, value: V): void {
    if (this.map.has(key)) this.map.delete(key);
    this.map.set(key, { value, storedAt: Date.now() });
    while (this.map.size > this.maxEntries) {
      const oldest = this.map.keys().next().value;
      if (oldest === undefined) break;
      this.map.delete(oldest);
    }
  }

  delete(key: string): void {
    this.map.delete(key);
  }

  deletePrefix(prefix: string): void {
    for (const key of this.map.keys()) {
      if (key.startsWith(prefix)) this.map.delete(key);
    }
  }

  clear(): void {
    this.map.clear();
  }
}

export interface LibraryPageSnapshot {
  items: MediaItem[];
  total: number;
}

class MediaCacheStore {
  readonly home = new BoundedCache<HomeData>(12, 60_000);
  readonly aggregated = new BoundedCache<AggregatedServerGroup[]>(12, 60_000);
  readonly detail = new BoundedCache<MediaDetail>(80, 120_000);
  readonly episodes = new BoundedCache<MediaItem[]>(40, 120_000);
  readonly libraryFilters = new BoundedCache<LibraryFilterOptions>(40, 300_000);
  readonly libraryPage = new BoundedCache<LibraryPageSnapshot>(40, 60_000);
  readonly personItems = new BoundedCache<MediaItem[]>(40, 180_000);

  invalidateServer(serverId: string): void {
    if (!serverId) return;
    const prefix = `${serverId}:`;
    this.home.delete(serverId);
    this.aggregated.clear();
    this.detail.deletePrefix(prefix);
    this.episodes.deletePrefix(prefix);
    this.libraryFilters.deletePrefix(prefix);
    this.libraryPage.deletePrefix(prefix);
    this.personItems.deletePrefix(prefix);
  }

  invalidateItem(serverId: string, itemId: string): void {
    if (serverId && itemId) {
      this.detail.delete(`${serverId}:${itemId}`);
      this.episodes.deletePrefix(`${serverId}:`);
      this.libraryPage.deletePrefix(`${serverId}:`);
      this.home.delete(serverId);
      this.aggregated.clear();
    } else if (itemId) {
      for (const cache of [this.detail]) {
        cache.clear();
      }
      this.home.clear();
      this.aggregated.clear();
      this.episodes.clear();
      this.libraryPage.clear();
    }
  }

  clearAll(): void {
    this.home.clear();
    this.aggregated.clear();
    this.detail.clear();
    this.episodes.clear();
    this.libraryFilters.clear();
    this.libraryPage.clear();
    this.personItems.clear();
  }
}

export const mediaCache = new MediaCacheStore();
