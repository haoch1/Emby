<script lang="ts">
  import type { MediaItem, PersonInfo } from '../../lib/api';
  import PosterCard from '../media/PosterCard.svelte';
  import Modal from '../ui/Modal.svelte';
  import StateView from '../ui/StateView.svelte';

  let {
    open = $bindable(false),
    person,
    works,
    busy,
    error,
    onRetry,
    onSelectWork,
    onRestoreFocus,
  }: {
    open?: boolean;
    person: PersonInfo | null;
    works: MediaItem[];
    busy: boolean;
    error: string;
    onRetry: () => void;
    onSelectWork: (item: MediaItem) => void;
    onRestoreFocus?: () => HTMLElement | null;
  } = $props();
</script>

<Modal
  bind:open
  size="xl"
  title={person ? `${person.name}的作品` : '演职员作品'}
  closeLabel="关闭作品列表"
  onCloseAutoFocus={(e) => {
    const trigger = onRestoreFocus?.();
    if (trigger?.isConnected) {
      e.preventDefault();
      trigger.focus({ preventScroll: true });
    }
  }}
>
  <div aria-busy={busy}>
    {#if busy}
      <StateView kind="loading" title="正在载入作品…" compact />
    {:else if error}
      <StateView kind="error" title="无法读取作品" description={error} actionLabel="重试" compact onAction={onRetry} />
    {:else if works.length}
      <div class="works-grid">
        {#each works as work (work.id)}
          <PosterCard item={work} fluid onOpen={onSelectWork} />
        {/each}
      </div>
    {:else}
      <StateView kind="empty" icon="film" title="此服务器暂无相关作品" compact />
    {/if}
  </div>
</Modal>

<style>
  .works-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(min(130px, 100%), 1fr));
    gap: 18px 14px;
  }
</style>
