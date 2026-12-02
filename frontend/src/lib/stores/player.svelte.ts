import { emby, errorMessage, isDemoMode, isWailsRuntime, type DanmakuComment, type DanmakuMatchStatus,
  type DanmakuPayload, type DanmakuSource, type MediaItem, type PlaybackCapabilities, type PlaybackSession,
  type PlaybackSnapshot, type PlaybackTelemetry, type SubtitleStyleConfig } from '../api';
import { appStore } from './app.svelte';
import { themeStore } from './theme.svelte';

export interface PlaybackOptions {
  fromBeginning?: boolean; mediaSourceId?: string; audioStreamIndex?: number; subtitleStreamIndex?: number; episodesQueue?: MediaItem[];
}
export interface ActivePlayback { item: MediaItem; session: PlaybackSession; episodesQueue: MediaItem[]; mediaSourceId?: string }
const blank: PlaybackSnapshot = { sessionId: '', paused: false, positionSeconds: 0, durationSeconds: 0,
  bufferedSeconds: 0, buffering: false, seeking: false, volume: 100, speed: 1, muted: false,
  audioTracks: [], subtitleTracks: [], chapters: [], activeAudioId: -1, primarySubId: -1, secondarySubId: -1 };

class PlayerStore {
  active = $state<ActivePlayback | null>(null);
  snapshot = $state<PlaybackSnapshot>({ ...blank });
  telemetry = $state<PlaybackTelemetry>({ sessionId: '' });
  capabilities = $state<PlaybackCapabilities>({ libmpvAvailable: false, compositionReady: false, libmpvPath: '', libmpvVersion: '', ffmpegAvailable: false });
  danmaku = $state<DanmakuMatchStatus | null>(null);
  comments = $state<DanmakuComment[]>([]);
  danmakuSources = $state<DanmakuSource[]>([]);
  danmakuHeatmap = $state<number[]>([]);
  danmakuBusy = $state(false);
  episodeBusy = $state(false);
  isStarting = $state(false);
  private generation = 0;
  private danmakuRevision = 0;
  private commandRevision = 0;
  private events?: Promise<void>;
  private poll?: ReturnType<typeof setInterval>;
  private queue = Promise.resolve();

  private listen() {
    if (!isWailsRuntime()) return Promise.resolve();
    return this.events ??= import('@wailsio/runtime').then(({ Events }) => {
      for (const event of ['state', 'position', 'tracks'] as const) {
        Events.On('playback:' + event, e => {
          const data = e.data as Partial<PlaybackSnapshot>;
          if (data.sessionId && data.sessionId === this.active?.session.sessionId) {
            this.snapshot = { ...this.snapshot, ...data };
          }
        });
      }
      Events.On('playback:telemetry', e => {
        const data = e.data as PlaybackTelemetry;
        if (data.sessionId === this.active?.session.sessionId) this.telemetry = data;
      });
      Events.On('playback:error', e => {
        const data = e.data as { sessionId: string; message: string };
        if (data.sessionId === this.active?.session.sessionId) appStore.showToast(data.message, 'error');
      });
    });
  }
  async loadCapabilities() {
    await this.listen();
    this.capabilities = await emby.getPlaybackCapabilities();
  }
  openPlayback(item: MediaItem, opts: PlaybackOptions = {}) {
    const generation = ++this.generation;
    this.isStarting = true;
    const task = this.queue.then(async () => {
      if (generation !== this.generation) return;
      await this.listen();
      if (this.active) await this.stop(this.snapshot.positionSeconds);
      if (generation !== this.generation) return;
      const { episodesQueue = [], ...request } = opts;
      const session = await emby.openPlayback({ ...request, serverId: item.serverId || appStore.session?.serverId || '', itemId: item.id });
      try {
        if (generation !== this.generation) { await emby.closePlayback(session.sessionId, session.startSeconds); return; }
        const snapshot = await emby.getPlaybackSnapshot(session.sessionId);
        if (generation !== this.generation) { await emby.closePlayback(session.sessionId, session.startSeconds); return; }
        this.snapshot = { ...blank, ...snapshot };
        this.telemetry = { sessionId: session.sessionId };
        this.active = { item, session, episodesQueue, mediaSourceId: session.mediaSourceId };
      } catch (err) { await emby.closePlayback(session.sessionId, session.startSeconds); throw err; }
      if (isDemoMode) {
        this.poll = setInterval(() => {
          const revision = this.commandRevision;
          void emby.getPlaybackSnapshot(session.sessionId).then(s => {
            if (this.active?.session.sessionId === s.sessionId && revision === this.commandRevision) this.snapshot = s;
          }).catch(() => {});
        }, 500);
      }
      void this.syncDanmaku().catch(err => appStore.showToast(errorMessage(err), 'error'));
    }).finally(() => { if (generation === this.generation) this.isStarting = false; });
    this.queue = task.catch(() => {});
    return task;
  }
  cancelPendingStart() { ++this.generation; this.isStarting = false; }
  async switchEpisode(ep: MediaItem) {
    if (this.episodeBusy || !this.active) return;
    this.episodeBusy = true;
    try { await this.openPlayback(ep, { episodesQueue: this.active.episodesQueue }); }
    finally { this.episodeBusy = false; }
  }
  async command(cmd: string, value?: unknown) {
    const id = this.active?.session.sessionId;
    if (!id) return;
    const revision = ++this.commandRevision;
    const snapshot = await emby.playbackCommand(id, cmd, JSON.stringify(value ?? null));
    if (id === this.active?.session.sessionId && revision === this.commandRevision) this.snapshot = snapshot;
    return snapshot;
  }
  async applySubtitleStyle(style: SubtitleStyleConfig) {
    if (this.active) await emby.applySubtitleStyle(this.active.session.sessionId, $state.snapshot(style));
  }
  setNativeVideoBounds(x: number, y: number, w: number, h: number, visible: boolean, seq: number) {
    return emby.setNativeVideoBounds(Math.round(x), Math.round(y), Math.max(0, Math.round(w)), Math.max(0, Math.round(h)), visible, seq);
  }
  close(positionSeconds?: number) {
    this.cancelPendingStart();
    const task = this.queue.then(() => this.stop(positionSeconds ?? this.snapshot.positionSeconds));
    this.queue = task.catch(() => {});
    return task;
  }
  private async stop(position: number) {
    const id = this.active?.session.sessionId;
    if (!id) return;
    await emby.closePlayback(id, position);
    clearInterval(this.poll);
    this.active = null;
    this.snapshot = { ...blank };
    this.comments = [];
    this.danmaku = null;
    this.danmakuHeatmap = [];
    ++this.danmakuRevision;
    this.danmakuBusy = false;
    void appStore.refresh();
  }
  async syncDanmaku() {
    const active = this.active;
    if (!active) return;
    const [status, sources] = await Promise.all([emby.getDanmakuStatus(active.item.id), emby.listDanmakuSources()]);
    if (active.session.sessionId !== this.active?.session.sessionId) return;
    this.danmaku = status;
    this.danmakuSources = sources ?? [];
    if (status.matched && status.episodeId && themeStore.prefs.danmaku.enabled) await this.loadDanmaku(status.episodeId, status.sourceId);
  }
  private async receive(load: (id: string) => Promise<DanmakuPayload>) {
    const active = this.active;
    if (!active) return;
    const revision = ++this.danmakuRevision;
    this.danmakuBusy = true;
    try {
      const data = await load(active.item.id);
      if (revision !== this.danmakuRevision || active.session.sessionId !== this.active?.session.sessionId) return;
      this.danmaku = data.status;
      this.comments = data.comments ?? [];
      this.danmakuHeatmap = data.heatmap ?? [];
    } finally { if (revision === this.danmakuRevision) this.danmakuBusy = false; }
  }
  loadDanmaku(episodeId: number, sourceId = '') { return this.receive(id => emby.loadDanmakuComments(id, episodeId, sourceId)); }
  importDanmakuXML(xml: string) { return this.receive(id => emby.importDanmakuXML(id, xml)); }
  async toggleDanmaku() {
    const enabled = !themeStore.prefs.danmaku.enabled;
    await themeStore.set('danmaku', { ...themeStore.prefs.danmaku, enabled });
    if (enabled && !this.comments.length) await this.syncDanmaku();
  }
}
export const playerStore = new PlayerStore();
