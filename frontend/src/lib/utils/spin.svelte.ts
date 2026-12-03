/** Reusable refresh icon spin controller for Svelte 5 components. */
export function createRefreshSpin(isBusy: () => boolean) {
  let turns = $state(0);
  let activeRequest = $state<number | null>(null);

  $effect(() => {
    if (activeRequest === null) return;
    if (!isBusy()) {
      activeRequest = null;
      return;
    }
    const timer = setInterval(() => {
      if (isBusy()) turns += 1;
    }, 920);
    return () => clearInterval(timer);
  });

  return {
    get turns() {
      return turns;
    },
    trigger() {
      turns += 1;
      activeRequest = turns;
    },
  };
}
