import type { EmbyBackend } from './types';
export * from './types';

export function isWailsRuntime(): boolean {
  if (typeof window === 'undefined') return false;
  return Boolean((window as Window & { chrome?: { webview?: unknown } }).chrome?.webview);
}
export const isDemoMode = !isWailsRuntime();
const backend = isDemoMode
  ? import('./mock').then(module => module.mockAdapter)
  : import('./wails').then(module => module.wailsAdapter);

export const emby: EmbyBackend = {
  getWindowState: (...args) => backend.then(api => api.getWindowState(...args)),
  windowMinimize: (...args) => backend.then(api => api.windowMinimize(...args)),
  windowToggleMaximize: (...args) => backend.then(api => api.windowToggleMaximize(...args)),
  windowToggleFullscreen: (...args) => backend.then(api => api.windowToggleFullscreen(...args)),
  windowSetAlwaysOnTop: (...args) => backend.then(api => api.windowSetAlwaysOnTop(...args)),
  windowClose: (...args) => backend.then(api => api.windowClose(...args)),
  getPlaybackCapabilities: (...args) => backend.then(api => api.getPlaybackCapabilities(...args)),
  getSession: (...args) => backend.then(api => api.getSession(...args)),
  listServers: (...args) => backend.then(api => api.listServers(...args)),
  saveServer: (...args) => backend.then(api => api.saveServer(...args)),
  deleteServer: (...args) => backend.then(api => api.deleteServer(...args)),
  switchServer: (...args) => backend.then(api => api.switchServer(...args)),
  parseServerText: (...args) => backend.then(api => api.parseServerText(...args)),
  listServerLines: (...args) => backend.then(api => api.listServerLines(...args)),
  saveServerLine: (...args) => backend.then(api => api.saveServerLine(...args)),
  deleteServerLine: (...args) => backend.then(api => api.deleteServerLine(...args)),
  switchServerLine: (...args) => backend.then(api => api.switchServerLine(...args)),
  testServerLines: (...args) => backend.then(api => api.testServerLines(...args)),
  getHomeData: (...args) => backend.then(api => api.getHomeData(...args)),
  getLatestShelf: (...args) => backend.then(api => api.getLatestShelf(...args)),
  getLibraries: (...args) => backend.then(api => api.getLibraries(...args)),
  getLibraryItems: (...args) => backend.then(api => api.getLibraryItems(...args)),
  getLibraryFilters: (...args) => backend.then(api => api.getLibraryFilters(...args)),
  getItemDetail: (...args) => backend.then(api => api.getItemDetail(...args)),
  getEpisodeDetail: (...args) => backend.then(api => api.getEpisodeDetail(...args)),
  getSeasons: (...args) => backend.then(api => api.getSeasons(...args)),
  getEpisodes: (...args) => backend.then(api => api.getEpisodes(...args)),
  getSimilarItems: (...args) => backend.then(api => api.getSimilarItems(...args)),
  getPersonItems: (...args) => backend.then(api => api.getPersonItems(...args)),
  searchMedia: (...args) => backend.then(api => api.searchMedia(...args)),
  searchPeople: (...args) => backend.then(api => api.searchPeople(...args)),
  toggleFavorite: (...args) => backend.then(api => api.toggleFavorite(...args)),
  markPlayed: (...args) => backend.then(api => api.markPlayed(...args)),
  resetProgress: (...args) => backend.then(api => api.resetProgress(...args)),
  getFavorites: (...args) => backend.then(api => api.getFavorites(...args)),
  openPlayback: (...args) => backend.then(api => api.openPlayback(...args)),
  playbackCommand: (...args) => backend.then(api => api.playbackCommand(...args)),
  applySubtitleStyle: (...args) => backend.then(api => api.applySubtitleStyle(...args)),
  setNativeVideoBounds: (...args) => backend.then(api => api.setNativeVideoBounds(...args)),
  getPlaybackSnapshot: (...args) => backend.then(api => api.getPlaybackSnapshot(...args)),
  closePlayback: (...args) => backend.then(api => api.closePlayback(...args)),
  refreshPlaybackStats: (...args) => backend.then(api => api.refreshPlaybackStats(...args)),
  searchRemoteSubtitles: (...args) => backend.then(api => api.searchRemoteSubtitles(...args)),
  loadRemoteSubtitle: (...args) => backend.then(api => api.loadRemoteSubtitle(...args)),
  pickLocalSubtitleFile: (...args) => backend.then(api => api.pickLocalSubtitleFile(...args)),
  addExternalSubtitle: (...args) => backend.then(api => api.addExternalSubtitle(...args)),
  syncDualSubtitles: (...args) => backend.then(api => api.syncDualSubtitles(...args)),
  syncAudioSubtitle: (...args) => backend.then(api => api.syncAudioSubtitle(...args)),
  getDanmakuStatus: (...args) => backend.then(api => api.getDanmakuStatus(...args)),
  rematchDanmaku: (...args) => backend.then(api => api.rematchDanmaku(...args)),
  searchDanmaku: (...args) => backend.then(api => api.searchDanmaku(...args)),
  loadDanmakuComments: (...args) => backend.then(api => api.loadDanmakuComments(...args)),
  importDanmakuXML: (...args) => backend.then(api => api.importDanmakuXML(...args)),
  listDanmakuSources: (...args) => backend.then(api => api.listDanmakuSources(...args)),
  saveDanmakuSources: (...args) => backend.then(api => api.saveDanmakuSources(...args)),
  listWatchRecords: (...args) => backend.then(api => api.listWatchRecords(...args)),
  removeWatchRecord: (...args) => backend.then(api => api.removeWatchRecord(...args)),
  clearWatchRecords: (...args) => backend.then(api => api.clearWatchRecords(...args)),
  getPreferences: (...args) => backend.then(api => api.getPreferences(...args)),
  savePreferences: (...args) => backend.then(api => api.savePreferences(...args)),
  resetPreferences: (...args) => backend.then(api => api.resetPreferences(...args)),
  getCacheStats: (...args) => backend.then(api => api.getCacheStats(...args)),
  clearCache: (...args) => backend.then(api => api.clearCache(...args)),
  openDataDir: (...args) => backend.then(api => api.openDataDir(...args)),
  getRuntimeLogs: (...args) => backend.then(api => api.getRuntimeLogs(...args)),
  clearRuntimeLogs: (...args) => backend.then(api => api.clearRuntimeLogs(...args)),
  checkForUpdates: (...args) => backend.then(api => api.checkForUpdates(...args)),
  downloadUpdate: (...args) => backend.then(api => api.downloadUpdate(...args)),
  applyUpdateAndRestart: (...args) => backend.then(api => api.applyUpdateAndRestart(...args)),
  cancelUpdate: (...args) => backend.then(api => api.cancelUpdate(...args)),
};

export function errorMessage(error: unknown): string {
  if (error instanceof Error) return error.message;
  if (typeof error === 'string' && error.trim()) return error;
  return '操作失败，请重试。';
}
