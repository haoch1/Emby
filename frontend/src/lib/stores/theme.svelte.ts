import { defaultPreferences, emby, type Preferences, type ThemeMode } from '../api';
export type { ThemeMode } from '../api/types';

function complete(prefs: Partial<Preferences>): Preferences {
  return { ...defaultPreferences, ...prefs,
    colorPipeline: { ...defaultPreferences.colorPipeline, ...prefs.colorPipeline },
    subtitle: { ...defaultPreferences.subtitle, ...prefs.subtitle },
    danmaku: { ...defaultPreferences.danmaku, ...prefs.danmaku },
    network: { ...defaultPreferences.network, ...prefs.network },
    hiddenLibraryIds: prefs.hiddenLibraryIds ?? [] };
}

class ThemeStore {
  prefs = $state<Preferences>(structuredClone(defaultPreferences));
  private system = typeof matchMedia === 'function' ? matchMedia('(prefers-color-scheme: dark)') : null;
  private dark = $state(this.system?.matches ?? false);
  mode = $derived(this.prefs.theme);
  resolvedTheme = $derived<'light' | 'dark'>(this.mode === 'system' ? (this.dark ? 'dark' : 'light') : this.mode);
  isLight = $derived(this.resolvedTheme === 'light');
  private tail = Promise.resolve();
  private revision = 0;
  private committed = structuredClone(defaultPreferences);
  constructor() {
    this.system?.addEventListener('change', event => { this.dark = event.matches; this.sync(); });
    this.sync();
  }
  private sync() {
    if (typeof document === 'undefined') return;
    const root = document.documentElement;
    root.dataset.theme = this.resolvedTheme;
    root.style.setProperty('--poster-scale', String({ compact: 0.84, standard: 1, large: 1.18 }[this.prefs.posterScale]));
  }
  async load() {
    const revision = this.revision;
    const prefs = complete(await emby.getPreferences());
    if (revision === this.revision) {
      this.committed = prefs;
      this.prefs = prefs;
      this.sync();
    }
  }
  set<K extends keyof Preferences>(key: K, val: Preferences[K]) {
    return this.patch({ [key]: val } as Partial<Preferences>);
  }
  patch(partial: Partial<Preferences>) {
    this.prefs = complete({ ...this.prefs, ...partial });
    const prefs = $state.snapshot(this.prefs);
    return this.persist(() => emby.savePreferences(prefs));
  }
  private persist(write: () => Promise<Preferences>) {
    const revision = ++this.revision;
    this.sync();
    const task = this.tail.then(async () => {
      this.committed = complete(await write());
    }).finally(() => {
      if (revision === this.revision) { this.prefs = this.committed; this.sync(); }
    });
    this.tail = task.catch(() => {});
    return task;
  }
  setMode(mode: ThemeMode) { return this.set('theme', mode); }
  reset() { return this.persist(() => emby.resetPreferences()); }
  buildSubtitleStyleConfig(hudVisible = false) {
    const style = $state.snapshot(this.prefs.subtitle);
    if (!hudVisible) style.hudLiftPct = 0;
    return style;
  }
}
export const themeStore = new ThemeStore();
