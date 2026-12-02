const viewCache = new Map<string, unknown>();

export function getCached<T>(key: string): T | undefined {
  return viewCache.get(key) as T | undefined;
}

export function setCached<T>(key: string, value: T): void {
  viewCache.set(key, value);
}

export function deleteCachedPrefix(prefix: string): void {
  for (const k of viewCache.keys()) {
    if (k.startsWith(prefix)) viewCache.delete(k);
  }
}

export function clearViewCache(): void {
  viewCache.clear();
}

export function estimateCacheStats(): { entries: number; label: string } {
  const entries = viewCache.size;
  if (entries === 0) return { entries: 0, label: '0 KB' };
  let approxBytes = 0;
  for (const val of viewCache.values()) {
    try {
      approxBytes += JSON.stringify(val).length * 2;
    } catch {
      approxBytes += 4096;
    }
  }
  const kb = Math.max(1, Math.round(approxBytes / 1024));
  const label = kb >= 1024 ? `${(kb / 1024).toFixed(1)} MB` : `${kb} KB`;
  return { entries, label };
}
