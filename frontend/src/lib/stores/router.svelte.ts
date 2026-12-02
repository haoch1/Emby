import type { LibraryView, MediaItem } from '../api/types';

export type TabId = 'search' | 'servers' | 'records' | 'settings';
export type SettingsTab = 'general' | 'playback' | 'subtitles' | 'danmaku' | 'network' | 'about';

class Router {
  selectedTab = $state<TabId>('servers');
  openedServerId = $state<string | null>(null);
  detailStack = $state<MediaItem[]>([]);
  currentDetailItem = $derived(this.detailStack.at(-1) ?? null);
  selectedLibrary = $state<LibraryView | null>(null);
  selectedSettingsTab = $state<SettingsTab>('general');

  selectTab(tab: TabId) {
    this.selectedTab = tab;
    this.openedServerId = null;
    this.selectedLibrary = null;
    this.clearDetail();
  }
  openServerHome(serverId: string) {
    this.openedServerId = serverId;
    this.selectedLibrary = null;
    this.clearDetail();
  }
  openDetail(item: MediaItem) {
    if (this.currentDetailItem?.id !== item.id || this.currentDetailItem.serverId !== item.serverId) {
      this.detailStack.push(item);
    }
  }
  popDetail() { this.detailStack.pop(); }
  clearDetail() { this.detailStack = []; }
  openLibrary(lib: LibraryView) {
    this.clearDetail();
    this.selectedLibrary = lib;
  }
  closeLibrary() { this.selectedLibrary = null; }
  openSettings(tab: SettingsTab = 'general') {
    this.selectTab('settings');
    this.selectedSettingsTab = tab;
  }
  back() {
    if (this.currentDetailItem) this.popDetail();
    else if (this.selectedLibrary) this.closeLibrary();
    else if (this.openedServerId) this.selectTab('servers');
  }
}
export const router = new Router();
