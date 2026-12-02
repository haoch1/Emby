import { emby, errorMessage, isWailsRuntime, type HomeData, type LibraryView, type ServerLine,
  type ServerProfile, type SessionState, type UpdateStatus, type WindowState } from '../api';
import { router, type TabId } from './router.svelte';
import { themeStore } from './theme.svelte';
import { clearViewCache } from './cache';

function historyFromStorage(): string[] {
  try {
    const value: unknown = JSON.parse(localStorage.getItem('emby.search.history') ?? '[]');
    return Array.isArray(value) ? value.filter((s): s is string => typeof s === 'string').slice(0, 20) : [];
  } catch { return []; }
}

class AppStore {
  session = $state<SessionState | null>(null);
  servers = $state<ServerProfile[]>([]);
  openedServerId = $derived(router.openedServerId);
  activeServer = $derived(this.servers.find(s => s.id === this.session?.serverId) ?? null);
  libraries = $state<LibraryView[]>([]);
  activeLines = $state<ServerLine[]>([]);
  activeLatencyMs = $derived(this.activeServer?.latencyMs ?? null);
  updateStatus = $state<UpdateStatus | null>(null);
  windowState = $state<WindowState>({ maximized: false, fullscreen: false, alwaysOnTop: false, focused: true });
  sidebarCollapsed = $derived(themeStore.prefs.sidebarCollapsed);
  searchQuery = $state('');
  searchHistory = $state(historyFromStorage());
  dataRevision = $state(0);
  refreshing = $state(false);
  homeData = $state<HomeData | null>(null);
  homeError = $state('');
  toast = $state<{ id: number; text: string; tone: 'neutral' | 'error' } | null>(null);
  serverEditorState = $state<{ open: boolean; server?: ServerProfile }>({ open: false });
  linePickerServerId = $state('');
  private toastTimer?: ReturnType<typeof setTimeout>;
  private revision = 0;
  private started = false;
  private serverQueue = Promise.resolve();

  async bootstrap() {
    const first = !this.started;
    this.started = true;
    if (first && isWailsRuntime()) {
      const { Events } = await import('@wailsio/runtime');
      Events.On('window:state', e => { this.windowState = e.data as WindowState; });
    }
    try {
      const [servers, session, state] = await Promise.all([emby.listServers(), emby.getSession(), emby.getWindowState()]);
      this.servers = servers ?? [];
      this.session = session;
      this.windowState = state;
      if (!this.activeServer) {
        if (!this.servers.length || this.openedServerId) router.selectTab('servers');
        this.clearMedia();
      } else {
        if (first) router.openServerHome(this.activeServer.id);
        await this.refresh();
      }
    } catch (err) { this.showToast(errorMessage(err), 'error'); }
  }
  toggleSidebar(next = !this.sidebarCollapsed) {
    return themeStore.set('sidebarCollapsed', next).catch(err => this.showToast(errorMessage(err), 'error'));
  }
  openServer(id: string) {
    const task = this.serverQueue.then(async () => {
      if (this.session?.serverId !== id) {
        this.session = await emby.switchServer(id);
        this.clearMedia();
      }
      router.openServerHome(id);
      await this.refresh();
    });
    this.serverQueue = task.catch(() => {});
    return task;
  }
  closeServerToTab(tab: TabId) { router.selectTab(tab); }
  async switchLine(id: string, lineId: string) {
    const server = await emby.switchServerLine(id, lineId);
    this.servers = this.servers.map(s => s.id === id ? server : s);
    if (id === this.session?.serverId) await this.refresh();
  }
  openServerEditor(existing?: ServerProfile) { this.serverEditorState = { open: true, server: existing }; }
  closeServerEditor() { this.serverEditorState = { open: false }; }
  openLinePicker(id = this.activeServer?.id) { this.linePickerServerId = id ?? ''; }
  closeLinePicker() { this.linePickerServerId = ''; }
  private clearMedia() {
    ++this.revision;
    this.homeData = null;
    this.libraries = [];
    this.activeLines = [];
    this.refreshing = false;
    this.homeError = '';
    clearViewCache();
  }
  async refresh() {
    const id = this.session?.serverId;
    const revision = ++this.revision;
    this.refreshing = true;
    this.homeError = '';
    try {
      const [servers, home, lines] = await Promise.all([
        emby.listServers(), id ? emby.getHomeData() : null, id ? emby.listServerLines(id) : [],
      ]);
      if (revision !== this.revision) return;
      this.servers = servers ?? [];
      this.homeData = home;
      this.libraries = home?.libraries ?? [];
      this.activeLines = lines ?? [];
      clearViewCache();
      this.dataRevision++;
    } catch (err) {
      if (revision === this.revision) this.homeError = errorMessage(err);
    } finally { if (revision === this.revision) this.refreshing = false; }
  }
  showToast(text: string, tone: 'neutral' | 'error' = 'neutral') {
    clearTimeout(this.toastTimer);
    this.toast = { id: Date.now(), text, tone };
    this.toastTimer = setTimeout(() => { this.toast = null; }, 3500);
  }
  private storeHistory(items: string[]) {
    this.searchHistory = items;
    try { localStorage.setItem('emby.search.history', JSON.stringify(items)); } catch { /* Session-only history. */ }
  }
  addSearchHistory(q: string) {
    const value = q.trim();
    if (value) this.storeHistory([value, ...this.searchHistory.filter(s => s !== value)].slice(0, 20));
  }
  removeSearchHistory(q: string) { this.storeHistory(this.searchHistory.filter(s => s !== q)); }
  clearSearchHistory() { this.storeHistory([]); }
}
export const appStore = new AppStore();
