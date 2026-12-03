import type { EmbyBackend } from './types';
export * from './types';

export function isWailsRuntime(): boolean {
  if (typeof window === 'undefined') return false;
  return Boolean((window as Window & { chrome?: { webview?: unknown } }).chrome?.webview);
}

export const isDemoMode = !isWailsRuntime();

const backend: Promise<EmbyBackend> = isDemoMode
  ? import('./mock').then((module) => module.mockAdapter)
  : import('./wails').then((module) => module.wailsAdapter);

export const emby = new Proxy({} as EmbyBackend, {
  get(_target, prop: string | symbol) {
    if (typeof prop !== 'string') return undefined;
    const key = prop as keyof EmbyBackend;
    return (...args: unknown[]) =>
      backend.then((api) => (api[key] as (...params: unknown[]) => unknown)(...args));
  },
});

export function errorMessage(error: unknown): string {
  if (error instanceof Error && error.message.trim()) return error.message;
  if (typeof error === 'string' && error.trim()) return error;
  return '操作失败，请重试';
}
