<script lang="ts">
  import { onMount } from 'svelte';
  import { themeStore } from '../../lib/stores/theme.svelte';
  import { playerStore } from '../../lib/stores/player.svelte';
  import { errorMessage, type ColorPipeline } from '../../lib/api';
  import PreferenceRow from './PreferenceRow.svelte';
  import ChoiceRow from './ChoiceRow.svelte';
  import ToggleRow from './ToggleRow.svelte';
  import { save } from './preferences';

  let p = $derived(themeStore.prefs);
  let pipeline = $derived(p.colorPipeline);
  let caps = $derived(playerStore.capabilities);
  let loading = $state(true);
  let error = $state('');
  async function load() {
    loading = true;
    error = '';
    try {
      await playerStore.loadCapabilities();
    } catch (err) {
      error = errorMessage(err);
    } finally {
      loading = false;
    }
  }
  onMount(() => {
    void load();
  });
  function setColor<K extends keyof ColorPipeline>(key: K, value: ColorPipeline[K]) {
    void save('colorPipeline', { ...themeStore.prefs.colorPipeline, [key]: value });
  }
  const speedChoices = [0.5, 0.75, 1, 1.25, 1.5, 1.75, 2, 3].map((v) => [String(v), v + '×'] as const);
  const stepChoices = [5, 10, 15, 30, 60].map((v) => [String(v), v + ' 秒'] as const);
</script>
<section class="pref-group"><h3>原生播放内核</h3><div class="pref-card">
  <PreferenceRow label="libmpv" detail={caps?.libmpvPath || ''}><span class="status">{loading ? '检测中…' : caps?.libmpvAvailable ? caps.libmpvVersion || '可用' : '未就绪'}</span></PreferenceRow>
  <PreferenceRow label="DirectComposition 合成"><span class="status">{loading ? '检测中…' : caps?.compositionReady ? '已就绪' : '未就绪'}</span></PreferenceRow>
  <PreferenceRow label="FFmpeg 语音活动检测（VAD）"><span class="status">{loading ? '检测中…' : caps?.ffmpegAvailable ? '可用' : '不可用'}</span></PreferenceRow>
  {#if error || caps?.error}<p class="pref-note" role="alert">{error || caps?.error} <button class="pref-button" onclick={load}>重新检测</button></p>{/if}
</div></section>
<section class="pref-group"><h3>解码与色彩</h3><div class="pref-card">
  <ToggleRow label="硬件解码" detail="硬件解码失败时自动切换到软件解码。" checked={p.hardwareDecode} onchange={v => save('hardwareDecode',v)}/>
  <ChoiceRow label="动态范围" value={pipeline.dynamicRange} choices={[['auto','自动'],['hdr','HDR'],['sdr','SDR']]} onchange={v => setColor('dynamicRange',v)}/>
  <ChoiceRow label="色调映射" value={pipeline.toneMapping} choices={[['auto','自动'],['bt.2446a','BT.2446a'],['spline','Spline'],['hable','Hable']]} onchange={v => setColor('toneMapping',v)}/>
  <ChoiceRow label="动态范围增强" value={pipeline.rangeBoost} choices={[['off','关闭'],['low','低'],['medium','中'],['high','高']]} onchange={v => setColor('rangeBoost',v)}/>
  <ChoiceRow label="色彩模式" value={pipeline.colorMode} choices={[['standard','标准'],['vivid','鲜艳'],['cinema','影院']]} onchange={v => setColor('colorMode',v)}/>
  <ToggleRow label="去交错" checked={pipeline.deinterlace} onchange={v => setColor('deinterlace',v)}/>
</div></section>
<section class="pref-group"><h3>播放行为</h3><div class="pref-card">
  <ChoiceRow label="默认倍速" value={String(p.defaultSpeed)} choices={speedChoices} onchange={v => save('defaultSpeed',Number(v))}/>
  <ChoiceRow label="快进和快退步长" value={String(p.seekStepSeconds)} choices={stepChoices} onchange={v => save('seekStepSeconds',Number(v))}/>
  <ToggleRow label="自动连播下一集" checked={p.autoPlayNext} onchange={v => save('autoPlayNext',v)}/>
  <ToggleRow label="自动跳过片头片尾" checked={p.skipIntroOutro} onchange={v => save('skipIntroOutro',v)}/>
</div></section>
<style>
  .status {
    font-size: 12px;
    max-width: 100%;
    text-align: right;
    overflow-wrap: anywhere;
    line-height: 1.45;
    font-variant-numeric: tabular-nums;
    color: var(--ink-2);
  }
</style>
