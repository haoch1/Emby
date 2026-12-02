<script lang="ts">
  import stillUrl from '../../lib/api/night-ferry.jpg?url';
  import type { PictureAdjustment } from './DecoderVideoDrawer.svelte';
  import type { ColorPipeline } from '../../lib/api';

  let { paused, picture, pipeline }: { paused: boolean; picture: PictureAdjustment; pipeline: ColorPipeline } = $props();
  let ratio = $derived(picture.aspect.includes(':') ? picture.aspect.split(':').map(Number).reduce((a,b) => a/b) : 2.39);
  let filter = $derived('brightness(' + (1 + picture.brightness / 150 + picture.gamma / 420) + ') contrast(' +
    (1 + picture.contrast / 160 + (pipeline.colorMode === 'cinema' ? .08 : 0)) + ') saturate(' +
    (1 + picture.saturation / 100 + (pipeline.colorMode === 'vivid' ? .25 : 0)) + ')');

</script>

<div class="film" class:fill={picture.aspect === 'fill'} style:--ratio={ratio} style:filter={filter}>
  <img src={stillUrl} alt="" class:paused />
</div>

<style>
  .film { position: absolute; left: 50%; top: 50%; translate: -50% -50%;
    width: min(100%, calc(100dvh * var(--ratio))); aspect-ratio: var(--ratio); overflow: hidden; pointer-events: none; }
  .film.fill { width: 100%; height: 100%; }
  img { width: 100%; height: 100%; display: block; object-fit: cover; object-position: center; animation: breathe 40s ease-in-out infinite alternate; }
  img.paused { animation-play-state: paused; }
  @keyframes breathe { to { transform: scale(1.026); } }
  @media (prefers-reduced-motion: reduce) { img { animation: none; } }
</style>
