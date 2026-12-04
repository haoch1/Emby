<script lang="ts">
  import InspectorControl from './InspectorControl.svelte';
  import { emby, errorMessage, isDemoMode, type RemoteSubtitleOption, type PlaybackSnapshot } from '../../lib/api';
  import { playerStore } from '../../lib/stores/player.svelte';

  import { previewCuesFromFile, type PreviewCue } from '../../lib/utils/captionDisplay';
  let { sessionId, onImported }: { sessionId: string; onImported: (id: number, cues: PreviewCue[]) => void } = $props();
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
    catch (err) { if (current()) message = errorMessage(err); }
    finally { busy = false; }
  }
  function search() {
    return run(async () => {
      results = [];
      const found = await emby.searchRemoteSubtitles(sessionId, language) ?? [];
      if (!current()) return;
      results = found;
      if (!results.length) message = '此语言没有可下载的字幕';
    });
  }
  function download(row: RemoteSubtitleOption) {
    return run(async () => {
      const updated = await emby.loadRemoteSubtitle(sessionId, row, secondary);
      if (current()) applyTrack(updated);
    });
  }
  async function addFile(path: string, cues?: PreviewCue[]) {
      const updated = await emby.addExternalSubtitle(sessionId, path, secondary);
      applyTrack(updated, cues);
  }
  function applyTrack(updated: PlaybackSnapshot, cues?: PreviewCue[]) {
      if (!current() || updated.sessionId !== sessionId) return;
      if (playerStore.snapshot) {
        playerStore.snapshot = { ...playerStore.snapshot, subtitleTracks: updated.subtitleTracks,
          primarySubId: updated.primarySubId, secondarySubId: updated.secondarySubId };
      }
      if (cues) onImported(secondary ? updated.secondarySubId : updated.primarySubId, cues);
      message = secondary ? '已载入本次播放的副字幕' : '已载入本次播放的主字幕';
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
      try {
        if (file.size > 8 * 1024 * 1024) throw new Error('字幕文件超过 8 MiB');
        const cues = previewCuesFromFile(await file.text(), file.name.split('.').at(-1));
        if (!cues.length) throw new Error('文件中没有可识别的字幕时间轴');
        if (current()) await addFile(file.name, cues);
      } finally {
        if (fileInput) fileInput.value = '';
      }
    });
  }
</script>

<section><h3>载入位置</h3><div class="inspector-group">
  <InspectorControl kind="select" label="载入字幕位置" value={secondary ? 'secondary' : 'primary'}
    options={[['primary','主字幕'],['secondary','副字幕']]} onSelect={value => { if (!busy) secondary = value === 'secondary'; }} />
</div></section>
<section><h3>在线字幕</h3>
  <div class="inspector-group">
    <InspectorControl kind="select" label="字幕搜索语言" value={language}
      options={[['chi','中文'],['eng','英语'],['jpn','日语'],['kor','韩语']]}
      onSelect={value => {
        if (busy || language === value) return;
        language = value;
        results = [];
        message = '';
      }} />
    <button type="button" class="choice" disabled={busy} onclick={search}>搜索字幕</button>
    {#each results as row (row.id)}
      <button type="button" class="choice" disabled={busy} onclick={() => download(row)}>
        <span class="result-label"><strong>{row.title}</strong>
          <small>{[row.provider, row.language, row.format?.toUpperCase()].filter(Boolean).join(' · ')} · 载入</small></span>
      </button>
    {/each}
  </div>
</section>
<section><h3>本地字幕</h3>
  {#if isDemoMode}<input hidden type="file" accept=".srt,.ass,.ssa,.vtt" bind:this={fileInput} onchange={e => importPreview(e.currentTarget.files?.[0])} />{/if}
  <div class="inspector-group">
    <button type="button" class="choice" disabled={busy} onclick={pickFile}>选择文件…</button>
  </div>
</section>
{#if busy || message}<small role="status">{busy ? '正在处理…' : message}</small>{/if}
