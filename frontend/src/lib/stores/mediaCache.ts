import type { AggregatedServerGroup, GalleryImage, HomeData, LibraryFilterOptions, LibraryView, MediaDetail, MediaItem, PersonInfo, SearchGroup } from '../api/types';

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
  private pending = new Map<string, Promise<V>>();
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
    this.pending.delete(key);
  }

  load(key: string, fetch: () => Promise<V>, refresh = false): Promise<V> {
    const cached = this.peek(key);
    if (cached?.fresh && !refresh) return Promise.resolve(cached.value);
    const pending = this.pending.get(key);
    if (pending) return pending;
    const request = fetch().then((value) => {
      if (this.pending.get(key) === request) this.set(key, value);
      return value;
    }).finally(() => {
      if (this.pending.get(key) === request) this.pending.delete(key);
    });
    this.pending.set(key, request);
    return request;
  }

  deletePrefix(prefix: string): void {
    for (const key of this.pending.keys()) {
      if (key.startsWith(prefix)) this.pending.delete(key);
    }
    for (const key of this.map.keys()) {
      if (key.startsWith(prefix)) this.map.delete(key);
    }
  }

  clear(): void {
    this.map.clear();
    this.pending.clear();
  }
}

export interface LibraryPageSnapshot {
  items: MediaItem[];
  total: number;
}

class MediaCacheStore {
  readonly home = new BoundedCache<HomeData>(12, 60_000);
  readonly views = new BoundedCache<LibraryView[]>(24, 120_000);
  readonly latest = new BoundedCache<MediaItem[]>(40, 60_000);
  readonly favorites = new BoundedCache<MediaItem[]>(12, 60_000);
  readonly search = new BoundedCache<{ mediaGroups: SearchGroup[]; peopleGroups: SearchGroup[]; revision: number }>(24, 60_000);
  readonly aggregated = new BoundedCache<AggregatedServerGroup[]>(12, 60_000);
  readonly detail = new BoundedCache<MediaDetail>(80, 120_000);
  readonly related = new BoundedCache<MediaItem[]>(50, 120_000);
  readonly credits = new BoundedCache<PersonInfo[]>(40, 120_000);
  readonly gallery = new BoundedCache<GalleryImage[]>(24, 180_000);
  readonly episodes = new BoundedCache<MediaItem[]>(40, 120_000);
  readonly libraryFilters = new BoundedCache<LibraryFilterOptions>(40, 300_000);
  readonly libraryPage = new BoundedCache<LibraryPageSnapshot>(40, 60_000);
  readonly personItems = new BoundedCache<MediaItem[]>(40, 180_000);
  readonly studioItems = new BoundedCache<MediaItem[]>(40, 180_000);

  invalidateServer(serverId: string): void {
    if (!serverId) return;
    const prefix = `${serverId}:`;
    this.home.delete(serverId);
    this.views.delete(serverId);
    this.latest.deletePrefix(prefix);
    this.favorites.delete(serverId);
    this.search.clear();
    this.aggregated.clear();
    this.detail.deletePrefix(prefix);
    this.related.deletePrefix(prefix);
    this.credits.deletePrefix(prefix);
    this.gallery.deletePrefix(prefix);
    this.episodes.deletePrefix(prefix);
    this.libraryFilters.deletePrefix(prefix);
    this.libraryPage.deletePrefix(prefix);
    this.personItems.deletePrefix(prefix);
    this.studioItems.deletePrefix(prefix);
  }

  invalidateItem(serverId: string, itemId: string): void {
    if (serverId && itemId) {
      this.latest.deletePrefix(`${serverId}:`);
      this.detail.delete(`${serverId}:${itemId}`);
      this.detail.deletePrefix(`${serverId}:${itemId}:season:`);
      this.credits.delete(`${serverId}:${itemId}`);
      this.gallery.delete(`${serverId}:${itemId}`);
      this.related.deletePrefix(`${serverId}:`);
      this.personItems.deletePrefix(`${serverId}:`);
      this.studioItems.deletePrefix(`${serverId}:`);
      this.episodes.deletePrefix(`${serverId}:`);
      this.libraryPage.deletePrefix(`${serverId}:`);
      this.home.delete(serverId);
      this.favorites.delete(serverId);
      this.search.clear();
      this.aggregated.clear();
    } else if (itemId) {
      this.latest.clear();
      this.detail.clear();
      this.related.clear();
      this.credits.clear();
      this.gallery.clear();
      this.personItems.clear();
      this.studioItems.clear();
      this.home.clear();
      this.favorites.clear();
      this.search.clear();
      this.aggregated.clear();
      this.episodes.clear();
      this.libraryPage.clear();
    }
  }

  clearAll(): void {
    this.views.clear();
    this.latest.clear();
    this.home.clear();
    this.favorites.clear();
    this.search.clear();
    this.aggregated.clear();
    this.detail.clear();
    this.related.clear();
    this.credits.clear();
    this.gallery.clear();
    this.episodes.clear();
    this.libraryFilters.clear();
    this.libraryPage.clear();
    this.personItems.clear();
    this.studioItems.clear();
  }
}

export const mediaCache = new MediaCacheStore();
