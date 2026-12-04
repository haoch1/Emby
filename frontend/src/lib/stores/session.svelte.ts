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
import { preferencesStore } from './preferences.svelte';
import { router } from './router.svelte';
import { uiStore } from './ui.svelte';

class SessionStore {
  session = $state<SessionState | null>(null);
  servers = $state<ServerProfile[]>([]);
  visibleServers = $derived.by(() => {
    const base = preferencesStore.showPrivateServers
      ? this.servers
      : this.servers.filter((s) => !s.private);
    if (preferencesStore.serverSortMode === 'lastWatched') {
      const map = preferencesStore.serverLastUsedAt;
      return [...base].sort((a, b) => (map[b.id] ?? 0) - (map[a.id] ?? 0));
    }
    return base;
  });
  openedServerId = $derived(router.openedServerId);
  activeServer = $derived(this.servers.find((s) => s.id === this.session?.serverId) ?? null);
  libraries = $state<LibraryView[]>([]);
  activeLines = $state<ServerLine[]>([]);
  activeLatencyMs = $derived(this.activeServer?.latencyMs ?? null);
  homeData = $state<HomeData | null>(null);
  homeError = $state('');
  refreshing = $state(false);
  dataRevision = $state(0);

  private revision = $state(0);
  get homeRevision() { return this.revision; }
  private started = false;
  private serverQueue = Promise.resolve();

  async bootstrap(): Promise<void> {
    const first = !this.started;
    this.started = true;
    try {
      const [servers, session] = await Promise.all([emby.listServers(), emby.getSession()]);
      const nextIds = new Set((servers ?? []).map((s) => s.id));
      for (const previous of this.servers) {
        if (!nextIds.has(previous.id)) mediaCache.invalidateServer(previous.id);
      }
      if (session?.serverId !== this.session?.serverId) this.clearMedia();
      this.servers = servers ?? [];
      this.session = session;
      if (!this.activeServer) {
        router.openedServerId = null;
        router.selectTab('servers');
        this.clearMedia();
      } else {
        if (first || this.openedServerId !== this.activeServer.id) router.openServerHome(this.activeServer.id);
        await this.refresh();
      }
    } catch (err) {
      uiStore.showToast(errorMessage(err), 'error');
    }
  }

  openServer(id: string): Promise<void> {
    preferencesStore.touchServerUsed(id);
    const task = this.serverQueue.then(async () => {
      const sameServer = this.session?.serverId === id;
      if (!sameServer) {
        this.session = await emby.switchServer(id);
        this.clearMedia();
        const cached = mediaCache.home.peek(id);
        if (cached) {
          this.homeData = cached.value;
          this.libraries = cached.value.libraries ?? [];
          this.homeError = '';
        }
      }
      router.openServerHome(id);
      uiStore.closeMobileNav();
      if (sameServer && this.homeData && mediaCache.home.peek(id)?.fresh) {
        return;
      }
      // Library and detail navigation only require the server switch itself.
      void this.refresh();
    });
    this.serverQueue = task.catch(() => {});
    return task;
  }

  async switchLine(id: string, lineId: string): Promise<void> {
    const server = await emby.switchServerLine(id, lineId);
    this.updateServer(server);
    if (id === this.session?.serverId) await this.refresh();
  }

  updateServer(profile: ServerProfile) {
    mediaCache.invalidateServer(profile.id);
    this.servers = this.servers.some((s) => s.id === profile.id)
      ? this.servers.map((s) => (s.id === profile.id ? profile : s))
      : [...this.servers, profile];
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

  getLibraries(id: string, refresh = false): Promise<LibraryView[]> {
    return mediaCache.views.load(id, async () => (await emby.getLibraries(id)) ?? [], refresh);
  }

  async refresh(force = false): Promise<void> {
    const id = this.session?.serverId;
    const revision = ++this.revision;
    const server = this.activeServer;
    this.refreshing = true;
    this.homeError = '';
    if (force && id) mediaCache.invalidateServer(id);
    const publish = (data: Partial<HomeData>) => {
      if (!server || revision !== this.revision) return;
      const base = this.homeData ?? { server, libraries: [], continueWatching: [], heroItems: [], latestShelves: [] };
      this.homeData = { ...base, ...data };
    };
    const showFailure = (err: unknown) => {
      if (revision !== this.revision) return;
      const message = errorMessage(err);
      if (!this.homeError || /\b(401|403|429)\b/.test(message)) this.homeError = message;
    };
    const onMediaFailure = (err: unknown): never => {
      showFailure(err);
      throw err;
    };
    try {
      const [servers, views, resume, lines] = await Promise.allSettled([
        emby.listServers(),
        id ? this.getLibraries(id, force).then((libraries) => {
          if (revision === this.revision) this.libraries = libraries;
          publish({ libraries });
        }, onMediaFailure) : null,
        id ? emby.getResumeItems(id).then((items) => publish({ continueWatching: items ?? [] }), onMediaFailure) : null,
        id ? emby.listServerLines(id) : [],
      ]);
      if (revision !== this.revision) return;
      if (servers.status === 'fulfilled') this.servers = servers.value ?? [];
      if (lines.status === 'fulfilled') this.activeLines = lines.value ?? [];
      if (id && this.homeData && views.status === 'fulfilled' && resume.status === 'fulfilled') {
        mediaCache.home.set(id, this.homeData);
      }
      for (const result of [lines, servers]) {
        if (result.status === 'rejected') showFailure(result.reason);
      }
      this.dataRevision++;
    } finally {
      if (revision === this.revision) this.refreshing = false;
    }
  }
}

export const sessionStore = new SessionStore();
