<script lang="ts">
  import DarkGlassControls from './DarkGlassControls.svelte';
  import { emby, errorMessage, isDemoMode, type RemoteSubtitleOption } from '../../lib/api';
  import { playerStore } from '../../lib/stores/player.svelte';

  import { previewCuesFromFile, type PreviewCue } from '../../lib/utils/captionDisplay';
  let { itemId, sessionId, onImported }: { itemId: string; sessionId: string; onImported: (id: number, cues: PreviewCue[]) => void } = $props();
  let fileInput = $state<HTMLInputElement>();
  let language = $state('chi');
  let results = $state<RemoteSubtitleOption[]>([]);
  let busy = $state(false);
  let message = $state('');
  let secondary = $state(false);
  const current = () => playerStore.active?.session.sessionId === sessionId;

  async function run(action: () => Promise<void>) {
    if (busy) return;
    busy = true; message = '';
    try { await action(); }
    catch (err) { message = errorMessage(err); }
    finally { busy = false; }
  }
  function search() {
    return run(async () => {
      results = [];
      results = await emby.searchRemoteSubtitles(itemId, language) ?? [];
      if (!results.length) message = '此语言没有可下载的字幕';
    });
  }
  function download(row: RemoteSubtitleOption) {
    return run(async () => {
      await emby.downloadRemoteSubtitle(itemId, row.id);
      message = '已保存到媒体库 · ' + row.title;
    });
  }
  async function addFile(path: string, cues?: PreviewCue[]) {
      const updated = await emby.addExternalSubtitle(sessionId, path, secondary);
      if (!current() || updated.sessionId !== sessionId) return;
      if (playerStore.snapshot) {
        playerStore.snapshot = { ...playerStore.snapshot, subtitleTracks: updated.subtitleTracks,
          primarySubId: updated.primarySubId, secondarySubId: updated.secondarySubId };
      }
      if (cues) onImported(secondary ? updated.secondarySubId : updated.primarySubId, cues);
      message = secondary ? '已载入本地副字幕' : '已载入本地主字幕';
  }
  function pickFile() {
    if (isDemoMode) { fileInput?.click(); return; }
    return run(async () => {
      const file = await emby.pickLocalSubtitleFile();
      if (current() && file?.filePath && !file.cancelled) await addFile(file.filePath);
    });
  }
  function importPreview(file?: File) {
    if (!file) return;
    return run(async () => {
      if (fileInput) fileInput.value = '';
      const cues = previewCuesFromFile(await file.text(), file.name.split('.').at(-1));
      if (!cues.length) throw new Error('文件中没有可识别的字幕时间轴');
      if (current()) await addFile(file.name, cues);
    });
  }
</script>

<section><h3>在线字幕</h3>
  <div class="inspector-group">
    <DarkGlassControls kind="select" label="字幕搜索语言" value={language}
      options={[['chi','中文'],['eng','英语'],['jpn','日语'],['kor','韩语']]} onSelect={value => language = value} />
    <button class="choice" disabled={busy} onclick={search}>搜索字幕</button>
    {#each results as row (row.id)}
      <button class="choice" disabled={busy} onclick={() => download(row)}>
        <span class="result-label"><strong>{row.title}</strong>
          <small>{[row.provider, row.language, row.format?.toUpperCase()].filter(Boolean).join(' · ')} · 下载</small></span>
      </button>
    {/each}
  </div>
</section>
<section><h3>本地字幕</h3>
  {#if isDemoMode}<input hidden type="file" accept=".srt,.ass,.ssa,.vtt" bind:this={fileInput} onchange={e => importPreview(e.currentTarget.files?.[0])} />{/if}
  <div class="inspector-group">
    <DarkGlassControls kind="select" label="本地字幕位置" value={secondary ? 'secondary' : 'primary'}
      options={[['primary','主字幕'],['secondary','副字幕']]} onSelect={value => secondary = value === 'secondary'} />
    <button class="choice" disabled={busy} onclick={pickFile}>选择文件…</button>
  </div>
</section>
{#if busy || message}<small role="status">{busy ? '正在处理…' : message}</small>{/if}
