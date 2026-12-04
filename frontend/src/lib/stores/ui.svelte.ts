import { emby, errorMessage, isWailsRuntime, type ServerProfile, type WindowState } from '../api';

export interface ToastMessage {
  id: number;
  text: string;
  tone: 'neutral' | 'error';
}

class UiStore {
  windowState = $state<WindowState>({
    maximized: false,
    fullscreen: false,
    alwaysOnTop: false,
    focused: true,
  });
  toast = $state<ToastMessage | null>(null);
  serverEditor = $state<{ open: boolean; server?: ServerProfile }>({ open: false });
  linePickerServerId = $state('');
  deleteServerTarget = $state<ServerProfile | null>(null);
  mobileNavOpen = $state(false);

  private toastTimer?: ReturnType<typeof setTimeout>;
  private listening = false;

  async initWindowEvents() {
    if (this.listening) return;
    this.listening = true;
    try {
      if (isWailsRuntime()) {
        const { Events } = await import('@wailsio/runtime');
        Events.On('window:state', (e) => {
          this.windowState = e.data as WindowState;
        });
      }
      this.windowState = await emby.getWindowState();
    } catch (err) {
      this.showToast(errorMessage(err), 'error');
    }
  }

  async syncWindowState() {
    try {
      this.windowState = await emby.getWindowState();
    } catch {
      /* Window state sync best-effort. */
    }
  }

  showToast(text: string, tone: 'neutral' | 'error' = 'neutral') {
    clearTimeout(this.toastTimer);
    this.toast = { id: Date.now(), text, tone };
    this.toastTimer = setTimeout(() => {
      this.toast = null;
    }, 3500);
  }

  dismissToast() {
    clearTimeout(this.toastTimer);
    this.toast = null;
  }

  openServerEditor(existing?: ServerProfile) {
    this.serverEditor = { open: true, server: existing };
  }

  closeServerEditor() {
    this.serverEditor = { open: false };
  }

  openLinePicker(serverId: string) {
    this.linePickerServerId = serverId;
  }

  closeLinePicker() {
    this.linePickerServerId = '';
  }

  openDeleteServer(server: ServerProfile) {
    this.deleteServerTarget = server;
  }

  closeDeleteServer() {
    this.deleteServerTarget = null;
  }

  openMobileNav() {
    this.mobileNavOpen = true;
  }

  closeMobileNav() {
    this.mobileNavOpen = false;
  }
}

export const uiStore = new UiStore();
