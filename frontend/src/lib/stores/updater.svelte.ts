import { emby, errorMessage, isWailsRuntime, type UpdateStatus } from '../api';
import { uiStore } from './ui.svelte';

const INITIAL_UPDATE_STATUS: UpdateStatus = {
  state: 'idle',
  currentVersion: '',
  latestVersion: '',
  releaseNotes: '',
  percent: 0,
};

class UpdaterStore {
  status = $state<UpdateStatus>({ ...INITIAL_UPDATE_STATUS });
  cancelling = $state(false);
  restarting = $state(false);
  private generation = 0;

  async load(): Promise<void> {
    if (this.status.currentVersion || this.status.state !== 'idle') return;
    const id = this.generation;
    try {
      const next = await emby.getUpdateStatus();
      if (id === this.generation) this.status = next;
    } catch (err) {
      if (id === this.generation) uiStore.showToast(errorMessage(err), 'error');
    }
  }

  async check(): Promise<void> {
    await this.run('check');
  }

  async download(): Promise<void> {
    await this.run('download');
  }

  private async run(action: 'check' | 'download'): Promise<void> {
    const id = ++this.generation;
    const previous = this.status;
    let unsubscribe: (() => void) | undefined;
    try {
      if (action === 'download') {
        this.status = { ...previous, state: 'downloading', percent: 0, error: '' };
        if (isWailsRuntime()) {
          const { Events, Updater } = await import('@wailsio/runtime');
          if (this.generation !== id) return;
          unsubscribe = Events.On(Updater.Events.DownloadProgress, (event) => {
            const p = event.data as { written: number; total: number };
            if (this.generation === id && p?.total > 0) {
              this.status = {
                ...previous,
                state: 'downloading',
                percent: Math.min(99, Math.floor((100 * p.written) / p.total)),
              };
            }
          });
        }
      } else {
        this.status = { ...previous, state: 'checking', error: '' };
      }
      const next = action === 'check' ? await emby.checkForUpdates() : await emby.downloadUpdate();
      if (this.generation === id) this.status = next;
    } catch (err) {
      if (this.generation === id) {
        this.status = { ...previous, state: 'error', error: errorMessage(err) };
      }
    } finally {
      unsubscribe?.();
    }
  }

  async cancel(): Promise<void> {
    if (this.cancelling) return;
    const id = this.generation;
    this.cancelling = true;
    try {
      const next = await emby.cancelUpdate();
      if (id === this.generation && next.state !== 'downloading') {
        this.generation++;
        this.status = next;
      }
    } catch (err) {
      uiStore.showToast(errorMessage(err), 'error');
    } finally {
      this.cancelling = false;
    }
  }

  async applyAndRestart(): Promise<void> {
    if (this.restarting) return;
    this.restarting = true;
    try {
      await emby.applyUpdateAndRestart();
    } catch (err) {
      uiStore.showToast(errorMessage(err), 'error');
    } finally {
      this.restarting = false;
    }
  }
}

export const updaterStore = new UpdaterStore();
