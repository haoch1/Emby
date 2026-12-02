export function hiddenLibraryKey(serverId: string, libraryId: string): string {
  return serverId ? `${serverId}:${libraryId}` : libraryId;
}

export function isLibraryHidden(
  hiddenIds: readonly string[] | undefined,
  serverId: string | undefined,
  libraryId: string,
): boolean {
  if (!hiddenIds?.length) return false;
  if (serverId && hiddenIds.includes(hiddenLibraryKey(serverId, libraryId))) return true;
  return hiddenIds.includes(libraryId);
}

export function toggleHiddenLibrary(
  hiddenIds: readonly string[] | undefined,
  serverId: string,
  libraryId: string,
  hide: boolean,
): string[] {
  const scoped = hiddenLibraryKey(serverId, libraryId);
  const filtered = (hiddenIds ?? []).filter((value) => value !== scoped && value !== libraryId);
  return hide ? [...filtered, scoped] : filtered;
}
