import { defaultPreferences, emby, type Preferences, type ThemeMode } from '../api';
import { toggleHiddenLibrary } from '../utils/libraries';

export type { ThemeMode } from '../api/types';

export type ServerListMode = 'dropdown' | 'sidebar';
export type ServerSortMode = 'manual' | 'lastWatched';

export interface UiPreferences {
  serverListMode: ServerListMode;
  serverSortMode: ServerSortMode;
  hideServerLastWatched: boolean;
  showPrivateServers: boolean;
  aggregateHiddenServerIds: string[];
  aggregateServerOrder: string[];
  serverLastUsedAt: Record<string, number>;
}

const UI_PREFS_STORAGE_KEY = 'emby.ui.preferences.v1';

function defaultDemoLastUsedAt(): Record<string, number> {
  const now = Date.now();
  return {
    'demo-1': now - 5 * 60_000,
    'demo-2': now - 2 * 3_600_000,
    'demo-3': now - 26 * 3_600_000,
  };
}

function defaultUiPreferences(): UiPreferences {
  return {
    serverListMode: 'dropdown',
    serverSortMode: 'manual',
    hideServerLastWatched: false,
    showPrivateServers: false,
    aggregateHiddenServerIds: [],
    aggregateServerOrder: [],
    serverLastUsedAt: defaultDemoLastUsedAt(),
  };
}

function sanitizeStringArray(value: unknown): string[] {
  if (!Array.isArray(value)) return [];
  return value.filter((item): item is string => typeof item === 'string' && item.length > 0);
}

function sanitizeLastUsedMap(value: unknown): Record<string, number> {
  if (!value || typeof value !== 'object' || Array.isArray(value)) {
    return defaultDemoLastUsedAt();
  }
  const out: Record<string, number> = {};
  for (const [key, ts] of Object.entries(value as Record<string, unknown>)) {
    if (typeof key === 'string' && typeof ts === 'number' && Number.isFinite(ts)) {
      out[key] = ts;
    }
  }
  return out;
}

function loadUiPreferences(): UiPreferences {
  const fallback = defaultUiPreferences();
  if (typeof localStorage === 'undefined') return fallback;
  try {
    const raw = localStorage.getItem(UI_PREFS_STORAGE_KEY);
    if (!raw) return fallback;
    const parsed = JSON.parse(raw) as Partial<UiPreferences>;
    return {
      serverListMode: parsed.serverListMode === 'sidebar' ? 'sidebar' : 'dropdown',
      serverSortMode: parsed.serverSortMode === 'lastWatched' ? 'lastWatched' : 'manual',
      hideServerLastWatched: Boolean(parsed.hideServerLastWatched),
      showPrivateServers: Boolean(parsed.showPrivateServers),
      aggregateHiddenServerIds: sanitizeStringArray(parsed.aggregateHiddenServerIds),
      aggregateServerOrder: sanitizeStringArray(parsed.aggregateServerOrder),
      serverLastUsedAt: parsed.serverLastUsedAt !== undefined
        ? sanitizeLastUsedMap(parsed.serverLastUsedAt)
        : fallback.serverLastUsedAt,
    };
  } catch {
    return fallback;
  }
}

function saveUiPreferences(ui: UiPreferences): void {
  if (typeof localStorage === 'undefined') return;
  try {
    localStorage.setItem(UI_PREFS_STORAGE_KEY, JSON.stringify(ui));
  } catch {
    // Ignore storage quota or private-mode errors.
  }
}

function completePreferences(prefs: Partial<Preferences>): Preferences {
  return {
    ...defaultPreferences,
    ...prefs,
    colorPipeline: { ...defaultPreferences.colorPipeline, ...prefs.colorPipeline },
    subtitle: { ...defaultPreferences.subtitle, ...prefs.subtitle },
    danmaku: { ...defaultPreferences.danmaku, ...prefs.danmaku },
    network: { ...defaultPreferences.network, ...prefs.network },
    hiddenLibraryIds: prefs.hiddenLibraryIds ?? [],
  };
}

class PreferencesStore {
  prefs = $state<Preferences>(structuredClone(defaultPreferences));
  private ui = $state<UiPreferences>(loadUiPreferences());
  private systemQuery = typeof matchMedia === 'function' ? matchMedia('(prefers-color-scheme: dark)') : null;
  private systemDark = $state(this.systemQuery?.matches ?? false);

  mode = $derived(this.prefs.theme);
  resolvedTheme = $derived<'light' | 'dark'>(
    this.mode === 'system' ? (this.systemDark ? 'dark' : 'light') : this.mode,
  );
  isLight = $derived(this.resolvedTheme === 'light');
  sidebarCollapsed = $derived(this.prefs.sidebarCollapsed);

  get serverListMode(): ServerListMode {
    return this.ui.serverListMode;
  }
  set serverListMode(value: ServerListMode) {
    this.setServerListMode(value);
  }
  setServerListMode(value: ServerListMode): void {
    this.patchUi({ serverListMode: value === 'sidebar' ? 'sidebar' : 'dropdown' });
  }

  get serverSortMode(): ServerSortMode {
    return this.ui.serverSortMode;
  }
  set serverSortMode(value: ServerSortMode) {
    this.setServerSortMode(value);
  }
  setServerSortMode(value: ServerSortMode): void {
    this.patchUi({ serverSortMode: value === 'lastWatched' ? 'lastWatched' : 'manual' });
  }

  get hideServerLastWatched(): boolean {
    return this.ui.hideServerLastWatched;
  }
  set hideServerLastWatched(value: boolean) {
    this.setHideServerLastWatched(value);
  }
  setHideServerLastWatched(value: boolean): void {
    this.patchUi({ hideServerLastWatched: Boolean(value) });
  }

  get showPrivateServers(): boolean {
    return this.ui.showPrivateServers;
  }
  set showPrivateServers(value: boolean) {
    this.setShowPrivateServers(value);
  }
  setShowPrivateServers(value: boolean): void {
    this.patchUi({ showPrivateServers: Boolean(value) });
  }

  get aggregateHiddenServerIds(): string[] {
    return this.ui.aggregateHiddenServerIds;
  }
  set aggregateHiddenServerIds(value: string[]) {
    this.setAggregateHiddenServerIds(value);
  }
  setAggregateHiddenServerIds(value: string[]): void {
    this.patchUi({ aggregateHiddenServerIds: [...new Set(value.filter(Boolean))] });
  }

  get aggregateServerOrder(): string[] {
    return this.ui.aggregateServerOrder;
  }
  set aggregateServerOrder(value: string[]) {
    this.setAggregateServerOrder(value);
  }
  setAggregateServerOrder(value: string[]): void {
    this.patchUi({ aggregateServerOrder: [...new Set(value.filter(Boolean))] });
  }

  get serverLastUsedAt(): Record<string, number> {
    return this.ui.serverLastUsedAt;
  }
  set serverLastUsedAt(value: Record<string, number>) {
    this.setServerLastUsedAt(value);
  }
  setServerLastUsedAt(value: Record<string, number>): void {
    this.patchUi({ serverLastUsedAt: { ...value } });
  }

  touchServerUsed(serverId: string, timestamp = Date.now()): void {
    if (!serverId) return;
    this.patchUi({
      serverLastUsedAt: {
        ...this.ui.serverLastUsedAt,
        [serverId]: timestamp,
      },
    });
  }

  private patchUi(partial: Partial<UiPreferences>): void {
    this.ui = { ...this.ui, ...partial };
    saveUiPreferences($state.snapshot(this.ui));
  }

  private writeTail = Promise.resolve();
  private initialRead?: Promise<void>;
  private revision = 0;
  private saving = false;
  private committed = structuredClone(defaultPreferences);

  constructor() {
    this.systemQuery?.addEventListener('change', (event) => {
      this.systemDark = event.matches;
      this.syncDocument();
    });
    this.syncDocument();
  }

  private syncDocument() {
    if (typeof document === 'undefined') return;
    const root = document.documentElement;
    root.dataset.theme = this.resolvedTheme;
    const scale = { compact: 0.84, standard: 1, large: 1.18 }[this.prefs.posterScale] ?? 1;
    root.style.setProperty('--poster-scale', String(scale));
  }

  load(): Promise<void> {
    return this.initialRead ??= emby.getPreferences().then((prefs) => {
      this.committed = completePreferences(prefs);
      if (!this.saving) {
        this.prefs = this.committed;
        this.syncDocument();
      }
    }).catch((err) => {
      this.initialRead = undefined;
      throw err;
    });
  }

  set<K extends keyof Preferences>(key: K, value: Preferences[K]): Promise<void> {
    return this.edit((base) => ({ ...base, [key]: value }));
  }

  setGroup<K extends 'subtitle' | 'danmaku' | 'colorPipeline' | 'network'>(key: K, changes: Partial<Preferences[K]>): Promise<void> {
    return this.edit((base) => ({ ...base, [key]: { ...base[key], ...changes } }));
  }

  setLibraryHidden(serverId: string, libraryId: string, hidden: boolean): Promise<void> {
    return this.edit((base) => ({
      ...base,
      hiddenLibraryIds: toggleHiddenLibrary(base.hiddenLibraryIds, serverId, libraryId, hidden),
    }));
  }

  private edit(apply: (base: Preferences) => Preferences): Promise<void> {
    this.prefs = apply(this.prefs);
    return this.persist(async () => {
      await this.load();
      return emby.savePreferences($state.snapshot(apply(this.committed)));
    });
  }

  private persist(write: () => Promise<Preferences>): Promise<void> {
    const revision = ++this.revision;
    this.saving = true;
    this.syncDocument();
    const task = this.writeTail
      .then(async () => {
        this.committed = completePreferences(await write());
      })
      .finally(() => {
        if (revision === this.revision) {
          this.saving = false;
          this.prefs = this.committed;
          this.syncDocument();
        }
      });
    this.writeTail = task.catch(() => {});
    return task;
  }

  setMode(mode: ThemeMode): Promise<void> {
    return this.set('theme', mode);
  }

  cycleTheme(): Promise<void> {
    const order: ThemeMode[] = ['system', 'light', 'dark'];
    const next = order[(order.indexOf(this.mode) + 1) % order.length];
    return this.setMode(next);
  }

  toggleSidebar(next = !this.sidebarCollapsed): Promise<void> {
    return this.set('sidebarCollapsed', next);
  }

  reset(): Promise<void> {
    this.prefs = structuredClone(defaultPreferences);
    return this.persist(async () => {
      await this.load();
      return emby.resetPreferences();
    });
  }

  buildSubtitleStyleConfig(hudVisible = false) {
    const style = $state.snapshot(this.prefs.subtitle);
    if (!hudVisible) style.hudLiftPct = 0;
    return style;
  }
}

export const preferencesStore = new PreferencesStore();
