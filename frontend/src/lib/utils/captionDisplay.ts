import type { SubtitleStyleConfig } from '../api/types';
export type CaptionStyle = SubtitleStyleConfig;
export type SubtitleConvertTC = 'off' | 's2t' | 't2s';

export interface PreviewCue { start: number; end: number; text: string }

// A long earlier cue may overlap several later cues. Prefix end times keep seeks logarithmic.
const endIndexes = new WeakMap<PreviewCue[], Float64Array>();
export function previewLines(cues: PreviewCue[], time: number): string[] {
  let ends = endIndexes.get(cues);
  if (!ends) {
    let end = 0;
    ends = Float64Array.from(cues, cue => end = Math.max(end, cue.end));
    endIndexes.set(cues, ends);
  }
  let first = 0, last = cues.length;
  while (first < last) {
    const mid = (first + last) >>> 1;
    if (ends[mid] <= time) first = mid + 1;
    else last = mid;
  }
  const lines: string[] = [];
  for (let i = first; i < cues.length && cues[i].start <= time; i++) {
    if (cues[i].end > time) lines.push(...cues[i].text.split('\n'));
  }
  return lines;
}

export function previewCuesFromFile(content: string, extension = ''): PreviewCue[] {
  const vtt = convertLocalSubtitleToVtt(content, extension);
  const seconds = (s: string) => s.split(':').reduce((n, part) => n * 60 + Number(part), 0);
  const cues: PreviewCue[] = [];
  for (const block of vtt.split(/\n\s*\n/)) {
    const match = /([\d:.]+)\s*-->\s*([\d:.]+)[^\n]*\n([\s\S]+)/.exec(block);
    if (match) cues.push({ start: seconds(match[1]), end: seconds(match[2]), text: match[3].replace(/<[^>]*>/g, '').trim() });
  }
  return cues.sort((a,b) => a.start - b.start);
}

export function buildCaptionTextShadow(outlineWidth: number, shadowOffset: number): string {
  const parts: string[] = [];
  const o = Math.max(0, Math.min(6, outlineWidth));
  if (o > 0.05) {
    const r = Math.min(3.2, o * 0.72);
    const d = (r * 0.72).toFixed(2);
    const f = r.toFixed(2);
    const col = 'rgba(0, 0, 0, 0.92)';
    parts.push(
      `-${f}px 0 0 ${col}`,
      `${f}px 0 0 ${col}`,
      `0 -${f}px 0 ${col}`,
      `0 ${f}px 0 ${col}`,
      `-${d}px -${d}px 0 ${col}`,
      `${d}px -${d}px 0 ${col}`,
      `-${d}px ${d}px 0 ${col}`,
      `${d}px ${d}px 0 ${col}`,
    );
  }
  const s = Math.max(0, Math.min(6, shadowOffset));
  if (s > 0.05) {
    parts.push(`0 ${s.toFixed(1)}px ${(s * 2.4 + 2).toFixed(1)}px rgba(0, 0, 0, 0.86)`);
  }
  return parts.length ? parts.join(', ') : 'none';
}

// Text conversion for the browser preview. Native subtitle conversion runs in internal/textconv.
const S2T_PAIRS: ReadonlyArray<[string, string]> = [
  ['别', '別'], ['兴', '興'], ['奋', '奮'], ['鲁', '魯'], ['滨', '濱'], ['逊', '遜'],
  ['谢', '謝'], ['这', '這'], ['个', '個'], ['们', '們'], ['来', '來'], ['对', '對'],
  ['时', '時'], ['间', '間'], ['开', '開'], ['关', '關'], ['语', '語'], ['双', '雙'],
  ['幕', '幕'], ['发', '發'], ['现', '現'], ['实', '實'], ['动', '動'], ['画', '畫'],
  ['质', '質'], ['节', '節'], ['点', '點'], ['电', '電'], ['影', '影'], ['视', '視'],
  ['频', '頻'], ['声', '聲'], ['音', '音'], ['轨', '軌'], ['体', '體'], ['样', '樣'],
  ['调', '調'], ['齐', '齊'], ['弹', '彈'], ['进', '進'], ['退', '退'], ['欢', '歡'],
  ['迎', '迎'], ['请', '請'], ['说', '說'], ['话', '話'], ['问', '問'], ['题', '題'],
  ['没', '沒'], ['还', '還'], ['为', '為'], ['什', '什'], ['么', '麼'], ['里', '裡'],
  ['后', '後'], ['过', '過'], ['让', '讓'], ['给', '給'], ['经', '經'], ['机', '機'],
  ['会', '會'], ['样', '樣'], ['头', '頭'], ['无', '無'], ['线', '線'], ['网', '網'],
  ['络', '絡'], ['连', '連'], ['接', '接'], ['载', '載'], ['简', '簡'], ['繁', '繁'],
  ['转', '轉'], ['换', '換'], ['隐', '隱'], ['静', '靜'], ['止', '止'], ['两', '兩'],
  ['秒', '秒'], ['控', '控'], ['制', '製'], ['栏', '欄'], ['显', '顯'], ['示', '示'],
  ['独', '獨'], ['立', '立'], ['微', '微'], ['主', '主'], ['副', '副'], ['轴', '軸'],
  ['与', '與'], ['同', '同'], ['步', '步'], ['渲', '渲'], ['染', '染'], ['支', '支'],
  ['持', '持'], ['自', '自'], ['动', '動'], ['感', '感'], ['觉', '覺'], ['听', '聽'],
  ['见', '見'], ['爱', '愛'], ['国', '國'], ['学', '學'], ['长', '長'], ['门', '門'],
  ['马', '馬'], ['鸟', '鳥'], ['鱼', '魚'], ['风', '風'], ['云', '雲'], ['车', '車'],
];

const S2T_MAP = new Map<string, string>(S2T_PAIRS);
const T2S_MAP = new Map<string, string>(S2T_PAIRS.map(([s, t]) => [t, s]));

export function convertCaptionText(text: string, mode: SubtitleConvertTC): string {
  if (!text || mode === 'off') return text;
  const map = mode === 's2t' ? S2T_MAP : T2S_MAP;
  let out = '';
  for (const ch of text) {
    out += map.get(ch) ?? ch;
  }
  return out;
}

export function convertLocalSubtitleToVtt(raw: string, formatHint = ''): string {
  const normalized = raw.replace(/^\uFEFF/, '').replace(/\r\n/g, '\n').replace(/\r/g, '\n').trim();
  if (!normalized) return 'WEBVTT\n\n';

  const ext = formatHint.toLowerCase();
  if (ext === 'vtt' || normalized.startsWith('WEBVTT')) {
    return normalized.startsWith('WEBVTT') ? normalized : `WEBVTT\n\n${normalized}`;
  }

  if (ext === 'ass' || ext === 'ssa' || normalized.includes('[Events]')) {
    const lines = normalized.split('\n');
    const cues: string[] = ['WEBVTT', ''];
    for (const line of lines) {
      if (!line.startsWith('Dialogue:')) continue;
      const body = line.slice('Dialogue:'.length).trim();
      const parts = body.split(',');
      if (parts.length < 10) continue;
      const start = formatAssTime(parts[1].trim());
      const end = formatAssTime(parts[2].trim());
      const text = parts
        .slice(9)
        .join(',')
        .replace(/\{[^}]*\}/g, '')
        .replace(/\\N|\\n/g, '\n')
        .replace(/\\h/g, ' ')
        .trim();
      if (start && end && text) {
        cues.push(`${start} --> ${end}`, text, '');
      }
    }
    return cues.join('\n');
  }

  // SRT -> WebVTT
  const vttBody = normalized.replace(/(\d{2}:\d{2}:\d{2}),(\d{3})/g, '$1.$2');
  return `WEBVTT\n\n${vttBody}\n`;
}

function formatAssTime(ts: string): string {
  const m = /^(\d+):(\d{2}):(\d{2})\.(\d{1,2})$/.exec(ts);
  if (!m) return '';
  const hh = m[1].padStart(2, '0');
  const mm = m[2];
  const ss = m[3];
  const ms = m[4].padEnd(3, '0').slice(0, 3);
  return `${hh}:${mm}:${ss}.${ms}`;
}
