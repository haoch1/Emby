import type {
  DanmakuAnimeMatch,
  DanmakuComment,
  DanmakuMatchStatus,
  DanmakuPayload,
  DanmakuSource,
} from './danmaku';
import type {
  AggregatedSection,
  AggregatedServerGroup,
  GalleryImage,
  HomeData,
  LibraryFilterOptions,
  LibraryQuery,
  LibraryView,
  MediaDetail,
  MediaItem,
  MediaPage,
  PersonInfo,
  SearchGroup,
  WatchRecord,
} from './media';
import type {
  LocalSubtitleSelection,
  PlaybackCapabilities,
  PlaybackOpenRequest,
  PlaybackSession,
  PlaybackSnapshot,
  PlaybackTelemetry,
  RemoteSubtitleOption,
  SubtitleSyncResult,
} from './playback';
import type { Preferences, SubtitleStyleConfig } from './preferences';
import type {
  ServerInput,
  ServerLine,
  ServerLineTest,
  ServerProfile,
  SessionState,
  WindowState,
} from './server';

export interface CacheStats {
  artworkBytes: number;
  artworkFiles: number;
  playbackBytes: number;
  playbackFiles: number;
}

export interface LogEntry {
  time: string;
  level: string;
  scope: string;
  message: string;
}

export interface UpdateStatus {
  state: 'idle' | 'checking' | 'available' | 'upToDate' | 'downloading' | 'ready' | 'error';
  currentVersion: string;
  latestVersion: string;
  releaseNotes: string;
  percent: number;
  error?: string;
  enabled?: boolean;
}

export interface EmbyBackend {
  getWindowState(): Promise<WindowState>;
  windowMinimize(): Promise<void>;
  windowToggleMaximize(): Promise<void>;
  windowToggleFullscreen(): Promise<void>;
  windowSetAlwaysOnTop(on: boolean): Promise<void>;
  windowClose(): Promise<void>;
  getPlaybackCapabilities(): Promise<PlaybackCapabilities>;
  getSession(): Promise<SessionState>;
  listServers(): Promise<ServerProfile[]>;
  saveServer(input: ServerInput): Promise<ServerProfile>;
  deleteServer(serverId: string): Promise<void>;
  switchServer(serverId: string): Promise<SessionState>;
  listServerLines(serverId: string): Promise<ServerLine[]>;
  syncServerLines(serverId: string): Promise<ServerProfile>;
  saveServerLine(serverId: string, line: ServerLine): Promise<ServerProfile>;
  deleteServerLine(serverId: string, lineId: string): Promise<ServerProfile>;
  switchServerLine(serverId: string, lineId: string): Promise<ServerProfile>;
  testServerLines(serverId: string): Promise<ServerLineTest[]>;
  getHomeData(): Promise<HomeData>;
  getResumeItems(serverId: string): Promise<MediaItem[]>;
  getLatestShelf(serverId: string, libraryId: string): Promise<MediaItem[]>;
  getLibraries(serverId?: string): Promise<LibraryView[]>;
  getLibraryItems(query: LibraryQuery): Promise<MediaPage>;
  getLibraryFilters(libraryId: string): Promise<LibraryFilterOptions>;
  getItemDetail(itemId: string): Promise<MediaDetail>;
  getItemDetailOverview(itemId: string): Promise<MediaDetail>;
  getItemCredits(itemId: string, seasonId: string, seriesId: string): Promise<PersonInfo[]>;
  getEpisodeDetailForSeason(itemId: string, seasonId: string): Promise<MediaDetail>;
  getEpisodeDetail(itemId: string): Promise<MediaDetail>;
  getSeasons(seriesId: string): Promise<MediaItem[]>;
  getEpisodes(seriesId: string, seasonId: string): Promise<MediaItem[]>;
  getSimilarItems(itemId: string, limit: number): Promise<MediaItem[]>;
  getItemGallery(itemId: string): Promise<GalleryImage[]>;
  getStudioItems(studioId: string, limit: number): Promise<MediaItem[]>;
  getStudioItemsByName(name: string, limit: number): Promise<MediaItem[]>;
  getPersonItemsByName(name: string, limit: number): Promise<MediaItem[]>;
  getPersonItems(personId: string, limit: number): Promise<MediaItem[]>;
  searchMedia(query: string, scopeServerId: string, limit: number): Promise<SearchGroup[]>;
  searchPeople(query: string, scopeServerId: string, limit: number): Promise<SearchGroup[]>;
  getAggregatedView(section: AggregatedSection, includePrivate?: boolean): Promise<AggregatedServerGroup[]>;
  toggleFavorite(itemId: string, isFavorite: boolean): Promise<boolean>;
  markPlayed(itemId: string, played: boolean): Promise<boolean>;
  resetProgress(itemId: string): Promise<void>;
  getFavorites(mediaType: string, limit: number): Promise<MediaItem[]>;
  openPlayback(req: PlaybackOpenRequest): Promise<PlaybackSession>;
  playbackCommand(sessionId: string, cmd: string, valueJson: string): Promise<PlaybackSnapshot>;
  applySubtitleStyle(sessionId: string, style: SubtitleStyleConfig): Promise<void>;
  setNativeVideoBounds(x: number, y: number, width: number, height: number, visible: boolean, seq: number): Promise<void>;
  getPlaybackSnapshot(sessionId: string): Promise<PlaybackSnapshot>;
  closePlayback(sessionId: string, positionSeconds: number): Promise<void>;
  refreshPlaybackStats(sessionId: string): Promise<PlaybackTelemetry>;
  searchRemoteSubtitles(sessionId: string, language: string): Promise<RemoteSubtitleOption[]>;
  loadRemoteSubtitle(sessionId: string, subtitle: RemoteSubtitleOption, asSecondary: boolean): Promise<PlaybackSnapshot>;
  pickLocalSubtitleFile(): Promise<LocalSubtitleSelection>;
  addExternalSubtitle(sessionId: string, filePath: string, asSecondary: boolean): Promise<PlaybackSnapshot>;
  syncDualSubtitles(sessionId: string): Promise<SubtitleSyncResult>;
  syncAudioSubtitle(sessionId: string): Promise<SubtitleSyncResult>;
  getDanmakuStatus(itemId: string): Promise<DanmakuMatchStatus>;
  rematchDanmaku(itemId: string): Promise<DanmakuMatchStatus>;
  searchDanmaku(keyword: string, sourceId: string): Promise<DanmakuAnimeMatch[]>;
  loadDanmakuComments(itemId: string, episodeId: number, sourceId: string): Promise<DanmakuPayload>;
  importDanmakuXML(itemId: string, xml: string): Promise<DanmakuPayload>;
  listDanmakuSources(): Promise<DanmakuSource[]>;
  saveDanmakuSources(sources: DanmakuSource[]): Promise<DanmakuSource[]>;
  listWatchRecords(filter: string): Promise<WatchRecord[]>;
  removeWatchRecord(recordId: string): Promise<void>;
  clearWatchRecords(): Promise<void>;
  getPreferences(): Promise<Preferences>;
  savePreferences(prefs: Preferences): Promise<Preferences>;
  resetPreferences(): Promise<Preferences>;
  getCacheStats(): Promise<CacheStats>;
  clearCache(scope: string): Promise<CacheStats>;
  openDataDir(): Promise<void>;
  getRuntimeLogs(level: string, query: string, limit: number): Promise<LogEntry[]>;
  clearRuntimeLogs(): Promise<void>;
  getUpdateStatus(): Promise<UpdateStatus>;
  checkForUpdates(): Promise<UpdateStatus>;
  downloadUpdate(): Promise<UpdateStatus>;
  applyUpdateAndRestart(): Promise<void>;
  cancelUpdate(): Promise<UpdateStatus>;
}
