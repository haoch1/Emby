<script lang="ts">
  import { onMount } from 'svelte';
  import { errorMessage, type ColorPipeline, type Preferences } from '../../lib/api';
  import { playerStore } from '../../lib/stores/player.svelte';
  import { preferencesStore } from '../../lib/stores/preferences.svelte';
  import { uiStore } from '../../lib/stores/ui.svelte';
  import Button from '../../components/ui/Button.svelte';
  import ChoiceRow from './ChoiceRow.svelte';
  import SettingsRow from './SettingsRow.svelte';
  import SettingsSection from './SettingsSection.svelte';
  import ToggleRow from './ToggleRow.svelte';

  let p = $derived(preferencesStore.prefs);
  let pipeline = $derived(p.colorPipeline);
  let caps = $derived(playerStore.capabilities);
  let loading = $state(true);
  let error = $state('');

  function save<K extends keyof Preferences>(key: K, value: Preferences[K]) {
    return preferencesStore
      .set(key, value)
      .catch((err) => uiStore.showToast(errorMessage(err), 'error'));
  }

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
    void preferencesStore.setGroup('colorPipeline', { [key]: value })
      .catch((err) => uiStore.showToast(errorMessage(err), 'error'));
  }

  const speedChoices = [0.5, 0.75, 1, 1.25, 1.5, 1.75, 2, 3].map(
    (v) => [String(v), `${v}×`] as const,
  );
  const stepChoices = [5, 10, 15, 30, 60].map((v) => [String(v), `${v} 秒`] as const);
</script>

<SettingsSection title="原生播放内核">
  <SettingsRow label="libmpv" detail={caps?.libmpvPath || ''}>
    <span class="cap-status tnum">
      {loading ? '检测中…' : caps?.libmpvAvailable ? caps.libmpvVersion || '可用' : '未就绪'}
    </span>
  </SettingsRow>
  <SettingsRow label="DirectComposition 合成">
    <span class="cap-status">{loading ? '检测中…' : caps?.compositionReady ? '已就绪' : '未就绪'}</span>
  </SettingsRow>
  <SettingsRow label="FFmpeg 语音活动检测（VAD）">
    <span class="cap-status">{loading ? '检测中…' : caps?.ffmpegAvailable ? '可用' : '不可用'}</span>
  </SettingsRow>
  {#if error || caps?.error}
    <p class="cap-error" role="alert">
      <span>{error || caps?.error}</span>
      <Button variant="subtle" size="sm" pill onclick={() => void load()}>重新检测</Button>
    </p>
  {/if}
</SettingsSection>

<SettingsSection title="解码与色彩">
  <ToggleRow
    label="硬件解码"
    checked={p.hardwareDecode}
    onchange={(v) => void save('hardwareDecode', v)}
  />
  <ChoiceRow
    label="动态范围"
    value={pipeline.dynamicRange}
    choices={[
      ['auto', '自动'],
      ['hdr', 'HDR'],
      ['sdr', 'SDR'],
    ]}
    onchange={(v) => setColor('dynamicRange', v)}
  />
  <ChoiceRow
    label="色调映射"
    value={pipeline.toneMapping}
    choices={[
      ['auto', '自动'],
      ['bt.2446a', 'BT.2446a'],
      ['spline', 'Spline'],
      ['hable', 'Hable'],
    ]}
    onchange={(v) => setColor('toneMapping', v)}
  />
  <ChoiceRow
    label="动态范围增强"
    value={pipeline.rangeBoost}
    choices={[
      ['off', '关闭'],
      ['low', '低'],
      ['medium', '中'],
      ['high', '高'],
    ]}
    onchange={(v) => setColor('rangeBoost', v)}
  />
  <ChoiceRow
    label="色彩模式"
    value={pipeline.colorMode}
    choices={[
      ['standard', '标准'],
      ['vivid', '鲜艳'],
      ['cinema', '影院'],
    ]}
    onchange={(v) => setColor('colorMode', v)}
  />
  <ToggleRow
    label="去交错"
    checked={pipeline.deinterlace}
    onchange={(v) => setColor('deinterlace', v)}
  />
</SettingsSection>

<SettingsSection title="播放行为">
  <ChoiceRow
    label="默认倍速"
    value={String(p.defaultSpeed)}
    choices={speedChoices}
    onchange={(v) => void save('defaultSpeed', Number(v))}
  />
  <ChoiceRow
    label="快进和快退步长"
    value={String(p.seekStepSeconds)}
    choices={stepChoices}
    onchange={(v) => void save('seekStepSeconds', Number(v))}
  />
  <ToggleRow
    label="自动连播下一集"
    checked={p.autoPlayNext}
    onchange={(v) => void save('autoPlayNext', v)}
  />
  <ToggleRow
    label="自动跳过片头片尾"
    checked={p.skipIntroOutro}
    onchange={(v) => void save('skipIntroOutro', v)}
  />
</SettingsSection>

<style>
  .cap-status {
    font-size: 12px;
    font-weight: 600;
    max-width: 100%;
    text-align: right;
    overflow-wrap: anywhere;
    color: var(--ink-2);
  }

  .cap-error {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    padding: 11px 16px;
    border-top: 1px solid var(--separator);
    font-size: 12.5px;
    color: var(--status-danger);
    overflow-wrap: anywhere;
  }
</style>
