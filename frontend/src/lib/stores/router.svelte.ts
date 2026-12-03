import type { LibraryView, MediaItem } from '../api/types';

export type TabId = 'home' | 'favorites' | 'aggregate' | 'search' | 'servers' | 'settings';
export type SettingsTab = 'general' | 'playback' | 'subtitles' | 'danmaku' | 'network' | 'about';

class RouterStore {
  selectedTab = $state<TabId>('servers');
  openedServerId = $state<string | null>(null);
  detailStack = $state<MediaItem[]>([]);
  currentDetailItem = $derived(this.detailStack.at(-1) ?? null);
  selectedLibrary = $state<LibraryView | null>(null);
  selectedSettingsTab = $state<SettingsTab>('general');
  private lastBrowseTab = $state<TabId>('home');

  selectTab(tab: TabId) {
    if (this.selectedTab !== tab && this.selectedTab !== 'search') {
      this.lastBrowseTab = this.selectedTab;
    }
    this.selectedTab = tab;
    this.selectedLibrary = null;
    this.clearDetail();
  }

  openServerHome(serverId: string) {
    this.openedServerId = serverId;
    this.selectedTab = 'home';
    this.lastBrowseTab = 'home';
    this.selectedLibrary = null;
    this.clearDetail();
  }

  openDetail(item: MediaItem) {
    if (
      this.currentDetailItem?.id !== item.id ||
      this.currentDetailItem.serverId !== item.serverId
    ) {
      this.detailStack.push(item);
    }
  }

  popDetail() {
    this.detailStack.pop();
  }

  clearDetail() {
    this.detailStack = [];
  }

  openLibrary(lib: LibraryView) {
    this.clearDetail();
    this.selectedLibrary = lib;
  }

  closeLibrary() {
    this.selectedLibrary = null;
  }

  openSettings(tab: SettingsTab = 'general') {
    this.selectTab('settings');
    this.selectedSettingsTab = tab;
  }

  back() {
    if (this.currentDetailItem) {
      this.popDetail();
      return;
    }
    if (this.selectedLibrary) {
      this.closeLibrary();
      return;
    }
    if (this.selectedTab === 'search') {
      const target =
        this.lastBrowseTab === 'home' && !this.openedServerId
          ? 'servers'
          : this.lastBrowseTab;
      this.selectTab(target);
      return;
    }
    if (this.selectedTab !== 'home' && this.selectedTab !== 'servers') {
      this.selectTab(this.openedServerId ? 'home' : 'servers');
    }
  }
}

export const router = new RouterStore();
