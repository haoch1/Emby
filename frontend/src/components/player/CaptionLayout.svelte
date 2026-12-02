<script lang="ts">
  import { buildCaptionTextShadow, convertCaptionText, type CaptionStyle } from '../../lib/utils/captionDisplay';

  let { primary, secondary, style, hudVisible }: {
    primary: string[]; secondary: string[]; style: CaptionStyle; hudVisible: boolean;
  } = $props();
  let pairs = $derived(Array.from({ length: Math.max(primary.length, secondary.length) }, (_, i) =>
    ({ primary: primary[i], secondary: secondary[i] })));
</script>

<div class="captions" aria-live="off" class:lifted={hudVisible && style.hudLiftPct > 0}
  style:--cap-bottom={style.bottomMarginPct + (hudVisible ? style.hudLiftPct : 0) + '%'}
  style:--cap-font={style.fontFamily} style:--cap-size={style.fontSize * style.scale + 'px'}
  style:--cap-secondary={style.secondaryScale} style:--cap-gap={style.lineGapPx + 'px'}
  style:--cap-bg={'rgba(0,0,0,' + style.bgOpacity + ')'} style:text-shadow={buildCaptionTextShadow(style.outlineWidth, style.shadowDepth)}>
  {#each pairs as pair}
    <div class="pair">
      {#if pair.primary}<span style:color={style.primaryColor}>{convertCaptionText(pair.primary, style.zhConvert)}</span>{/if}
      {#if pair.secondary}<span class="secondary" style:color={style.secondaryColor}>{convertCaptionText(pair.secondary, style.zhConvert)}</span>{/if}
    </div>
  {/each}
</div>

<style>
  .captions { position: absolute; z-index: 12; inset-inline: 3%; display: grid; justify-items: center;
    gap: calc(var(--cap-gap) * 1.35); pointer-events: none; text-align: center;
    font: 650 clamp(13px, calc(var(--cap-size) * var(--caption-unit, 1)), 100px)/1.18 var(--cap-font), "Microsoft YaHei UI", sans-serif;
    transition: bottom 230ms cubic-bezier(.22,1,.36,1); }
  .captions { bottom: var(--cap-bottom); }
  .captions.lifted { bottom: max(134px, calc(var(--cap-bottom) + 18px)); }
  @media (max-width: 730px) { .captions.lifted { bottom: max(158px, calc(var(--cap-bottom) + 18px)); } }
  .pair { display: grid; gap: var(--cap-gap); justify-items: center; }
  span { background: var(--cap-bg); border-radius: 3px; padding: 0 .12em; white-space: pre-line; }
  .secondary { font-size: calc(1em * var(--cap-secondary)); font-weight: 600; }
</style>
