export type ThemeMode = 'system' | 'light' | 'dark';
export interface Preferences {
  theme: ThemeMode;
  sidebarCollapsed: boolean;
  showCarousel: boolean;
  showRatingBadges: boolean;
  showUnplayedBadges: boolean;
  posterScale: 'compact' | 'standard' | 'large';
  hiddenLibraryIds: string[];
  hardwareDecode: boolean;
  colorPipeline: ColorPipeline;
  defaultSpeed: number;
  seekStepSeconds: number;
  autoPlayNext: boolean;
  skipIntroOutro: boolean;
  subtitle: SubtitleStyleConfig;
  danmaku: DanmakuPreferences;
  network: NetworkPreferences;
  updateChannel: 'stable' | 'prerelease';
}
export interface ColorPipeline {
  dynamicRange: 'auto' | 'hdr' | 'sdr';
  toneMapping: 'auto' | 'bt.2446a' | 'spline' | 'hable';
  rangeBoost: 'off' | 'low' | 'medium' | 'high';
  colorMode: 'standard' | 'vivid' | 'cinema';
  deinterlace: boolean;
}
export interface SubtitleStyleConfig {
  primaryLang: string;
  secondaryLang: string;
  dualEnabled: boolean;
  rememberPerSeries: boolean;
  fontFamily: string;
  fontSize: number;
  scale: number;
  secondaryScale: number;
  primaryColor: string;
  secondaryColor: string;
  outlineWidth: number;
  shadowDepth: number;
  bgOpacity: number;
  bottomMarginPct: number;
  lineGapPx: number;
  hudLiftPct: number;
  overrideAss: string;
  zhConvert: 'off' | 's2t' | 't2s';
  autoAlignEnabled: boolean;
}
export interface DanmakuPreferences {
  enabled: boolean;
  autoMatch: boolean;
  zhConvert: 'off' | 's2t' | 't2s';
  opacity: number;
  fontSize: number;
  speed: number;
  displayArea: number;
  maxLines: number;
  bold: boolean;
  showHeatmap: boolean;
  offsetSeconds: number;
  blockKeywords: string;
  sources: DanmakuSource[];
}
export interface NetworkPreferences {
  proxyMode: 'system' | 'direct' | 'custom';
  proxyUrl: string;
  allowInsecureTls: boolean;
  redirectCacheEnabled: boolean;
  prefetchConcurrency: number;
  imageCacheLimitMB: number;
}
export interface VideoAdjust {
  brightness: number;
  contrast: number;
  saturation: number;
  gamma: number;
}
export const defaultPreferences: Preferences = {
  theme: 'system', sidebarCollapsed: false, showCarousel: true, showRatingBadges: true,
  showUnplayedBadges: true, posterScale: 'standard', hiddenLibraryIds: [], hardwareDecode: true,
  colorPipeline: { dynamicRange: 'auto', toneMapping: 'auto', rangeBoost: 'off', colorMode: 'standard', deinterlace: false },
  defaultSpeed: 1, seekStepSeconds: 10, autoPlayNext: true, skipIntroOutro: false,
  subtitle: { primaryLang: 'zh-Hans', secondaryLang: 'en', dualEnabled: false, rememberPerSeries: true,
    fontFamily: 'Segoe UI Variable Display', fontSize: 36, scale: 1, secondaryScale: 0.68, primaryColor: '#FFFFFF',
    secondaryColor: '#F5A623', outlineWidth: 3, shadowDepth: 2, bgOpacity: 0, bottomMarginPct: 8,
    lineGapPx: 6, hudLiftPct: 8, overrideAss: 'no', zhConvert: 'off', autoAlignEnabled: false },
  danmaku: { enabled: false, autoMatch: true, zhConvert: 'off', opacity: 0.8, fontSize: 24, speed: 1,
    displayArea: 0.5, maxLines: 10, bold: false, showHeatmap: true, offsetSeconds: 0, blockKeywords: '',
    sources: [{ id: 'dandan-official', name: '弹弹Play 官方源', address: 'https://api.dandanplay.net/api/v2' }] },
  network: { proxyMode: 'system', proxyUrl: '', allowInsecureTls: false, redirectCacheEnabled: true,
    prefetchConcurrency: 0, imageCacheLimitMB: 512 }, updateChannel: 'stable',
};

export interface WindowState { maximized: boolean; fullscreen: boolean; alwaysOnTop: boolean; focused: boolean }
export interface ServerLine { id: string; name: string; address: string; primary?: boolean; active?: boolean; password?: string }
export interface ServerLineTest { id: string; latencyMs: number; error?: string }
export interface ServerProfile {
  id: string; name: string; address: string; username: string; serverType?: 'emby' | 'jellyfin';
  activeLineId?: string; activeLineName?: string; latencyMs?: number; private?: boolean;
}
export interface ServerInput extends Omit<ServerProfile, 'id'> { id?: string; password?: string; token?: string; userId?: string }
export interface ParsedServerHint { accessToken?: string; userId?: string; serverType?: 'emby' | 'jellyfin'; lines?: ServerLine[]; name?: string; address: string; username?: string; password?: string }
export interface SessionState { serverId?: string; serverName?: string; username?: string; userId?: string }
export interface LibraryView {
  id: string; name: string; serverId?: string; originalTitle?: string; collectionType?: string;
  itemCount?: number; primaryImageUrl?: string; backdropImageUrl?: string;
}
export interface MediaItem {
  id: string; name: string; type: string; serverId: string; originalTitle?: string; overview?: string;
  year?: number; premiereDate?: string; runtimeTicks?: number; positionTicks?: number; played?: boolean;
  isFavorite?: boolean; communityRating?: number; criticRating?: number; tmdbRating?: number; imdbRating?: number;
  genres?: string[]; taglines?: string[]; seriesId?: string; seriesName?: string; seasonId?: string;
  seasonNumber?: number; episodeNumber?: number; unplayedCount?: number; primaryImageUrl?: string;
  backdropImageUrl?: string; thumbImageUrl?: string; logoImageUrl?: string; mediaBadges?: string[];
  resolutionLabel?: string; hdrLabel?: string; fileSizeBytes?: number; container?: string;
  videoCodec?: string; audioCodec?: string; frameRate?: number;
}
export interface HomeShelf { libraryId: string; title: string; items: MediaItem[] }
export interface HomeData { server: ServerProfile; heroItems: MediaItem[]; libraries: LibraryView[]; continueWatching: MediaItem[]; latestShelves: HomeShelf[]; shelfError?: string }
export interface LibraryQuery {
  libraryId: string; start?: number; limit?: number; query?: string; sortBy?: string; sortOrder?: string;
  genre?: string; year?: number; played?: boolean; favorite?: boolean; mediaType?: string;
  startIndex?: number; searchTerm?: string; unplayedOnly?: boolean; favoritesOnly?: boolean;
  order?: string; search?: string; filters?: { genre?: string; year?: number; watched?: string; favorite?: boolean };
}
export interface MediaPage { items: MediaItem[]; total: number }
export interface LibraryFilterOptions { genres: string[]; years: number[]; types: string[] }
export interface SearchGroup { serverId: string; serverName: string; items: MediaItem[]; total?: number; error?: string }
export interface TrackInfo { id: number; title: string; language?: string; codec?: string; embyIndex?: number; type?: string; selected?: boolean }
export interface MediaStream {
  index: number; type: string; codec: string; displayTitle: string; title?: string; language?: string; isDefault?: boolean;
}
export type PlaybackTrackInfo = TrackInfo;
export interface MediaSourceInfo {
  id: string; name: string; container?: string; sizeBytes?: number; bitrate?: number; videoCodec?: string;
  audioCodec?: string; width?: number; height?: number; fps?: number; hdrLabel?: string; resolutionLabel?: string;
  mediaStreams: MediaStream[];
}
export interface PersonInfo { id: string; name: string; role?: string; type?: string; primaryImageUrl?: string }
export interface ChapterInfo { name: string; startTicks: number; imageUrl?: string }
export interface MediaDetail {
  item: MediaItem; mediaSources: MediaSourceInfo[]; chapters: ChapterInfo[]; people: PersonInfo[];
  similar: MediaItem[]; seasons: MediaItem[]; externalIds: Record<string,string>; peopleError?: string; seasonsError?: string;
}
export interface PlaybackCapabilities { libmpvAvailable: boolean; libmpvVersion: string; libmpvPath: string; compositionReady: boolean; ffmpegAvailable: boolean; error?: string }
export interface PlaybackOpenRequest {
  serverId: string; itemId: string; fromBeginning?: boolean; mediaSourceId?: string; audioStreamIndex?: number; subtitleStreamIndex?: number;
}
export interface PlaybackSession {
  sessionId: string; serverId: string; itemId: string; mediaSourceId: string; title: string; subtitle: string;
  durationSeconds: number; startSeconds: number; posterUrl: string; activeLineName: string; audioTracks: TrackInfo[];
  subtitleTracks: TrackInfo[]; chapters: ChapterInfo[]; activeAudioId: number; primarySubId: number; secondarySubId: number;
  skipIntroStart: number | null; skipIntroEnd: number | null; skipOutroStart: number | null; videoSpec: MediaSourceInfo;
}
export interface PlaybackSnapshot {
  sessionId: string; positionSeconds: number; durationSeconds: number; bufferedSeconds: number; paused: boolean;
  seeking: boolean; buffering: boolean; volume: number; muted: boolean; speed: number; audioTracks: TrackInfo[];
  subtitleTracks: TrackInfo[]; chapters: ChapterInfo[]; activeAudioId: number; primarySubId: number;
  secondarySubId: number; firstFrameReady?: boolean; hardwareDecode?: boolean; colorPipeline?: ColorPipeline; videoAdjust?: VideoAdjust;
  currentChapter?: number; primarySubDelay?: number; secondarySubDelay?: number; audioDelay?: number; ended?: boolean;
}
export interface PlaybackTelemetry {
  sessionId: string; hwdecCurrent?: string; videoCodec?: string; width?: number; height?: number;
  fps?: number; droppedFrames?: number; videoBitrateKbps?: number; audioCodec?: string; audioChannels?: number;
  hdrTransfer?: string; toneMapping?: string; cacheSpeedBps?: number; bufferedSeconds?: number;
}
export interface RemoteSubtitleOption { id: string; title: string; language: string; provider: string; format: string }
export interface LocalSubtitleSelection { filePath: string; cancelled?: boolean }
export interface SubtitleSyncResult { offsetSeconds: number; confidence: number; method: string; summary?: string }
export interface DanmakuSource { id: string; name: string; address: string }
export interface DanmakuMatchStatus { itemId: string; episodeId?: number; sourceId?: string; matched: boolean; count: number }
export interface DanmakuAnimeMatch { episodeId: number; animeTitle: string; episodeTitle: string; sourceId: string }
export interface DanmakuComment { timeSeconds: number; mode: 'top' | 'scroll' | 'bottom'; color: number; text: string }
export interface DanmakuPayload { comments: DanmakuComment[]; heatmap: number[]; status: DanmakuMatchStatus }
export interface WatchRecord { id: string; serverId: string; itemId: string; title: string; positionSeconds: number; durationSeconds: number; lastWatchedAt: string; posterUrl?: string; seriesName?: string; seasonNumber?: number; episodeNumber?: number; played?: boolean; mediaSourceId?: string; updatedAt?: string; imageUrl?: string; positionTicks?: number; durationTicks?: number }
export interface CacheStats { artworkBytes: number; artworkFiles: number; playbackBytes: number; playbackFiles: number }
export interface LogEntry { time: string; level: string; scope: string; message: string }
export interface UpdateStatus {
  state: 'idle' | 'checking' | 'available' | 'upToDate' | 'downloading' | 'ready' | 'error';
  currentVersion: string; latestVersion: string; releaseNotes: string; percent: number; error?: string; enabled?: boolean;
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
  parseServerText(raw: string): Promise<ParsedServerHint>;
  listServerLines(serverId: string): Promise<ServerLine[]>;
  saveServerLine(serverId: string, line: ServerLine): Promise<ServerProfile>;
  deleteServerLine(serverId: string, lineId: string): Promise<ServerProfile>;
  switchServerLine(serverId: string, lineId: string): Promise<ServerProfile>;
  testServerLines(serverId: string): Promise<ServerLineTest[]>;
  getHomeData(): Promise<HomeData>;
  getLatestShelf(serverId: string, libraryId: string): Promise<MediaItem[]>;
  getLibraries(serverId?: string): Promise<LibraryView[]>;
  getLibraryItems(query: LibraryQuery): Promise<MediaPage>;
  getLibraryFilters(libraryId: string): Promise<LibraryFilterOptions>;
  getItemDetail(itemId: string): Promise<MediaDetail>;
  getEpisodeDetail(itemId: string): Promise<MediaDetail>;
  getSeasons(seriesId: string): Promise<MediaItem[]>;
  getEpisodes(seriesId: string, seasonId: string): Promise<MediaItem[]>;
  getSimilarItems(itemId: string, limit: number): Promise<MediaItem[]>;
  getPersonItems(personId: string, limit: number): Promise<MediaItem[]>;
  searchMedia(query: string, scopeServerId: string, limit: number): Promise<SearchGroup[]>;
  searchPeople(query: string, scopeServerId: string, limit: number): Promise<SearchGroup[]>;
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
  checkForUpdates(): Promise<UpdateStatus>;
  downloadUpdate(): Promise<UpdateStatus>;
  applyUpdateAndRestart(): Promise<void>;
  cancelUpdate(): Promise<UpdateStatus>;
}
