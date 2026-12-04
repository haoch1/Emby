// Only resize local Emby renditions. The original-quality preference deliberately
// omits maxWidth; signed remote URLs and demo artwork must also remain intact.
function cardSize(src: string, maxWidth: number): string {
  if (!src.startsWith('/artwork/') && !src.startsWith('/api/artwork/')) return src;
  const url = new URL(src, 'http://localhost');
  if (Number(url.searchParams.get('maxWidth')) <= maxWidth) return src;
  url.searchParams.set('maxWidth', String(maxWidth));
  return url.pathname + url.search;
}

export function cardArtwork(sources: () => (string | undefined)[], maxWidth: number) {
  const urls = $derived(sources().filter((url): url is string => Boolean(url)).map(url => cardSize(url, maxWidth)));
  let failed = $state<string[]>([]);
  return {
    get src() { return urls.find(url => !failed.includes(url)); },
    onerror(event: Event) {
      const image = event.currentTarget as HTMLImageElement;
      const src = image.getAttribute('src');
      if (src && urls.includes(src) && !failed.includes(src)) {
        if (image.currentSrc) {
          const entries = performance.getEntriesByName(image.currentSrc, 'resource');
          const timing = entries.at(-1) as PerformanceResourceTiming | undefined;
          if (timing && [401, 403, 429].includes(timing.responseStatus)) {
            failed = [...urls];
            return;
          }
        }
        failed = [...failed.filter(url => urls.includes(url)), src];
      }
    },
  };
}
