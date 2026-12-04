<script module lang="ts">
  export interface PictureAdjustment { aspect: string; brightness: number; contrast: number; saturation: number; gamma: number }
  export const neutralPicture: PictureAdjustment = { aspect: 'auto', brightness: 0, contrast: 0, saturation: 0, gamma: 0 };
</script>
<script lang="ts">
  import InspectorControl from './InspectorControl.svelte';
  import Icon from '../ui/Icon.svelte';
  import { defaultPreferences, type ColorPipeline } from '../../lib/api';
  let { badges, line, hw, pipeline, picture, onHardware, onPipeline, onPicture, onLine, onTelemetry }: {
    badges: string[]; line: string; hw: boolean; pipeline: ColorPipeline; picture: PictureAdjustment;
    onHardware: (hw: boolean) => void; onPipeline: (p: ColorPipeline) => void; onPicture: (p: PictureAdjustment) => void;
    onLine: () => void; onTelemetry: () => void;
  } = $props();
  const controls = [
    { key: 'dynamicRange', label: '动态范围', choices: [['auto','自动'],['hdr','HDR'],['sdr','SDR']] },
    { key: 'toneMapping', label: '色调映射', choices: [['auto','自动'],['bt.2446a','BT.2446A'],['spline','Spline'],['hable','Hable']] },
    { key: 'rangeBoost', label: '动态范围增强', choices: [['off','关闭'],['low','低'],['medium','中'],['high','高']] },
    { key: 'colorMode', label: '色彩模式', choices: [['standard','标准'],['vivid','鲜艳'],['cinema','影院']] },
  ] as const;
  const eq = [{ key: 'brightness', name: '亮度' }, { key: 'contrast', name: '对比度' },
    { key: 'saturation', name: '饱和度' }, { key: 'gamma', name: '伽马' }] as const;
</script>

<section><h3>媒体信息</h3>
  <div class="inspector-group">
    <p class="detail">{badges.join(' · ') || '正在读取流媒体参数…'}</p>
    <button type="button" class="choice" onclick={onTelemetry}>
      <span>详细流媒体参数</span><span class="accessory"><Icon name="info" size={14} /><Icon name="chevron-right" size={13} strokeWidth={2.2} /></span>
    </button>
  </div>
</section>
<section><h3>解码与线路</h3>
  <div class="inspector-group">
    <InspectorControl kind="switch" label="硬件解码" checked={hw} onToggle={onHardware} />
    <button type="button" class="choice" onclick={onLine}><span>切换播放线路</span><span class="accessory">{line || '当前服务器'}<Icon name="chevron-right" size={13} strokeWidth={2.2} /></span></button>
  </div>
</section>
<section><h3>色彩管理</h3>
  <div class="inspector-group">
    {#each controls as field (field.key)}
      <InspectorControl kind="select" label={field.label} value={pipeline[field.key]} options={field.choices}
        onSelect={value => onPipeline({ ...pipeline, [field.key]: value })} />
    {/each}
    <InspectorControl kind="switch" label="反交错" checked={pipeline.deinterlace}
      onToggle={deinterlace => onPipeline({ ...pipeline, deinterlace })} />
    <InspectorControl kind="select" label="画面比例" value={picture.aspect}
      options={[['auto','原始比例'], ['16:9','16:9'], ['21:9','21:9'], ['4:3','4:3'], ['fill','填满窗口']]}
      onSelect={aspect => onPicture({ ...picture, aspect })} />
  </div>
</section>
<section><h3>色彩均衡</h3>
  <div class="inspector-group">
    {#each eq as field (field.key)}
      <InspectorControl kind="range" label={field.name} min={-100} max={100} step={1} value={picture[field.key]}
        onInput={value => onPicture({ ...picture, [field.key]: value })} />
    {/each}
    <button type="button" class="choice" onclick={() => { onPipeline({ ...defaultPreferences.colorPipeline }); onPicture({ ...neutralPicture }); }}>恢复默认色彩</button>
  </div>
</section>
