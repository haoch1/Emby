import {
  emby,
  errorMessage,
  type HomeData,
  type LibraryView,
  type ServerLine,
  type ServerProfile,
  type SessionState,
} from '../api';
import { mediaCache } from './mediaCache';
import { router } from './router.svelte';
import { uiStore } from './ui.svelte';

class SessionStore {
  session = $state<SessionState | null>(null);
  servers = $state<ServerProfile[]>([]);
  openedServerId = $derived(router.openedServerId);
  activeServer = $derived(this.servers.find((s) => s.id === this.session?.serverId) ?? null);
  libraries = $state<LibraryView[]>([]);
  activeLines = $state<ServerLine[]>([]);
  activeLatencyMs = $derived(this.activeServer?.latencyMs ?? null);
  homeData = $state<HomeData | null>(null);
  homeError = $state('');
  refreshing = $state(false);
  dataRevision = $state(0);

  private revision = 0;
  private started = false;
  private serverQueue = Promise.resolve();

  async bootstrap(): Promise<void> {
    const first = !this.started;
    this.started = true;
    try {
      const [servers, session] = await Promise.all([emby.listServers(), emby.getSession()]);
      this.servers = servers ?? [];
      this.session = session;
      if (!this.activeServer) {
        if (!this.servers.length || this.openedServerId) router.selectTab('servers');
        this.clearMedia();
      } else {
        if (first) router.openServerHome(this.activeServer.id);
        await this.refresh();
      }
    } catch (err) {
      uiStore.showToast(errorMessage(err), 'error');
    }
  }

  openServer(id: string): Promise<void> {
    const task = this.serverQueue.then(async () => {
      const sameServer = this.session?.serverId === id;
      if (!sameServer) {
        this.session = await emby.switchServer(id);
        const cached = mediaCache.home.peek(id);
        if (cached) {
          this.homeData = cached.value;
          this.libraries = cached.value.libraries ?? [];
          this.homeError = '';
        } else {
          this.clearMedia();
        }
      }
      router.openServerHome(id);
      uiStore.closeMobileNav();
      if (sameServer && this.homeData && mediaCache.home.peek(id)?.fresh) {
        return;
      }
      await this.refresh();
    });
    this.serverQueue = task.catch(() => {});
    return task;
  }

  async switchLine(id: string, lineId: string): Promise<void> {
    mediaCache.invalidateServer(id);
    const server = await emby.switchServerLine(id, lineId);
    this.servers = this.servers.map((s) => (s.id === id ? server : s));
    if (id === this.session?.serverId) await this.refresh();
  }

  updateServerLatency(serverId: string, latencyMs: number) {
    this.servers = this.servers.map((s) => (s.id === serverId ? { ...s, latencyMs } : s));
  }

  openActiveLinePicker() {
    if (this.activeServer?.id) uiStore.openLinePicker(this.activeServer.id);
  }

  clearMedia() {
    ++this.revision;
    this.homeData = null;
    this.libraries = [];
    this.activeLines = [];
    this.refreshing = false;
    this.homeError = '';
  }

  async refresh(): Promise<void> {
    const id = this.session?.serverId;
    const revision = ++this.revision;
    this.refreshing = true;
    this.homeError = '';
    try {
      const [servers, home, lines] = await Promise.all([
        emby.listServers(),
        id ? emby.getHomeData() : null,
        id ? emby.listServerLines(id) : [],
      ]);
      if (revision !== this.revision) return;
      this.servers = servers ?? [];
      this.homeData = home;
      this.libraries = home?.libraries ?? [];
      if (id && home) mediaCache.home.set(id, home);
      this.activeLines = lines ?? [];
      this.dataRevision++;
    } catch (err) {
      if (revision === this.revision) this.homeError = errorMessage(err);
    } finally {
      if (revision === this.revision) this.refreshing = false;
    }
  }
}

export const sessionStore = new SessionStore();
