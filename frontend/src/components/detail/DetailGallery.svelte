<script lang="ts">
  import { emby, errorMessage, type GalleryImage, type MediaItem } from '../../lib/api';
  import { mediaCache } from '../../lib/stores/mediaCache';
  import MediaShelf from '../media/MediaShelf.svelte';
  import Button from '../ui/Button.svelte';
  import ErrorBanner from '../ui/ErrorBanner.svelte';
  import Icon from '../ui/Icon.svelte';
  import IconButton from '../ui/IconButton.svelte';
  import Modal from '../ui/Modal.svelte';
  import StateView from '../ui/StateView.svelte';

  let { item, serverId, initial }: { item: MediaItem; serverId: string; initial: GalleryImage[] } = $props();
  let open = $state(false);
  let all = $state.raw<GalleryImage[] | null>(null);
  let images = $derived(all ?? initial);
  let selectedUrl = $state('');
  let index = $derived(Math.max(0, images.findIndex((image) => image.url === selectedUrl)));
  let active = $derived(images[index]);
  let busy = $state(false);
  let failure = $state('');
  let failedUrl = $state('');
  let trigger: HTMLElement | null = null;
  let galleryEl: HTMLElement;

  let lastItemKey = $state('');
  let itemKey = $derived(`${serverId}:${item.id}`);

  $effect(() => {
    if (itemKey !== lastItemKey) {
      lastItemKey = itemKey;
      all = null;
      failure = '';
      failedUrl = '';
      selectedUrl = '';
      open = false;
      busy = false;
    }
  });

  function thumbnail(src: string) {
    if (!src.startsWith('/artwork/') && !src.startsWith('/api/artwork/')) return src;
    const url = new URL(src, 'https://localhost');
    if (Number(url.searchParams.get('maxWidth')) <= 480) return src;
    url.searchParams.set('maxWidth', '480');
    return url.pathname + url.search;
  }

  function imageName(image: GalleryImage, idx: number) {
    const kind = image.type.toLowerCase() === 'screenshot' ? '剧照' : '背景图';
    return `${kind} ${idx + 1}`;
  }

  async function loadGallery(force = false) {
    const key = itemKey;
    const snapshotInitial = initial;
    if (busy) return;
    busy = true;
    failure = '';
    try {
      const result = await mediaCache.gallery.load(key, () => emby.getItemGallery(item.id), force);
      if (itemKey === key) {
        all = result?.length ? result : snapshotInitial;
      }
    } catch (err) {
      if (itemKey === key) failure = errorMessage(err);
    } finally {
      if (itemKey === key) busy = false;
    }
  }

  function show(url = '') {
    trigger = document.activeElement instanceof HTMLElement ? document.activeElement : null;
    selectedUrl = url;
    open = true;
    if (!all) void loadGallery();
  }

  function move(direction: number) {
    if (images.length > 1) selectedUrl = images[(index + direction + images.length) % images.length].url;
  }

  function onKey(event: KeyboardEvent) {
    if (!open || images.length < 2 || event.defaultPrevented || event.altKey || event.ctrlKey || event.metaKey) return;
    if (event.key === 'ArrowLeft' || event.key === 'ArrowRight') {
      event.preventDefault();
      move(event.key === 'ArrowLeft' ? -1 : 1);
    }
  }
</script>

<svelte:window onkeydown={onKey} />

<div bind:this={galleryEl}>
{#if images.length}
  <MediaShelf title="相册" actionLabel="查看全部图片" onAction={() => show()} gap={12}>
    {#each images as image, idx (image.url)}
      <button class="thumb" type="button" aria-label={'查看' + imageName(image, idx)} onclick={() => show(image.url)}>
        <img src={thumbnail(image.url)} alt={imageName(image, idx)} loading="lazy" decoding="async" />
      </button>
    {/each}
  </MediaShelf>
{:else}
  <section class="gallery-head">
    <h2>相册</h2>
    <Button variant="secondary" size="sm" onclick={() => show()}>查看相册</Button>
  </section>
{/if}
</div>

<Modal bind:open title={item.name + ' · 相册'} size="xl" closeLabel="关闭相册"
  onCloseAutoFocus={(event) => {
    const button = trigger?.isConnected ? trigger : galleryEl?.querySelector('button:not(:disabled)');
    if (button instanceof HTMLElement) { event.preventDefault(); button.focus({ preventScroll: true }); }
  }}>
  {#snippet headerActions()}
    {#if active}
      <span class="counter" aria-live="polite">{index + 1} / {images.length}</span>
      {#if images.length > 1}
        <IconButton label="上一张" onclick={() => move(-1)}><Icon name="chevron-left" /></IconButton>
        <IconButton label="下一张" onclick={() => move(1)}><Icon name="chevron-right" /></IconButton>
      {/if}
    {/if}
  {/snippet}
  {#if failure}
    <ErrorBanner message={'相册读取失败：' + failure} onRetry={() => void loadGallery(true)} />
  {/if}
  {#if active}
    {#if active.url === failedUrl}
      <StateView kind="error" title="图片加载失败" actionLabel="重新载入图片" compact onAction={() => (failedUrl = '')} />
    {:else}
      <img class="preview" src={active.url} alt={item.name + ' · ' + imageName(active, index)}
        onerror={(event) => (failedUrl = event.currentTarget.getAttribute('src') ?? '')} />
    {/if}
  {:else if busy}
    <StateView kind="loading" title="正在读取相册…" compact />
  {:else if !failure}
    <StateView kind="empty" icon="film" title="服务器暂无相册图片" compact />
  {/if}
</Modal>

<style>
  .gallery-head { display: flex; align-items: center; justify-content: space-between; gap: 12px; }
  h2 { font-size: 17px; font-weight: 700; color: var(--ink-1); }
  .thumb { flex: 0 0 auto; width: clamp(150px, 20vw, 240px); aspect-ratio: 16 / 9;
    overflow: hidden; border-radius: var(--r-md); background: var(--surface); }
  .thumb img { width: 100%; height: 100%; object-fit: cover; }
  .preview { display: block; margin: auto; width: 100%; max-height: 70vh; object-fit: contain; }
  .counter { font-size: 13px; color: var(--ink-2); font-variant-numeric: tabular-nums; }
</style>
