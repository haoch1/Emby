export interface DanmakuBlockRule {
  raw: string;
  kind: 'keyword' | 'regex';
  pattern: string;
  flags?: string;
  regex?: RegExp;
  error?: string;
}

/**
 * Splits a blocklist string into tokens on `,`, `，`, or newlines while strictly
 * preserving commas inside `/regex/flags` literals (including `[...]` character classes
 * and `\/` escaped slashes, e.g. `/剧透{1,3}|前方高能/i, 广告`).
 */
export function splitDanmakuRuleTokens(raw: string): string[] {
  const tokens: string[] = [];
  let current = '';
  let inRegex = false;
  let inCharClass = false;
  let escaped = false;

  const pushCurrent = () => {
    const trimmed = current.trim();
    if (trimmed) tokens.push(trimmed);
    current = '';
  };

  for (let i = 0; i < raw.length; i++) {
    const ch = raw[i];

    if (inRegex) {
      if (ch === '\r' || ch === '\n') {
        inRegex = false;
        inCharClass = false;
        escaped = false;
        pushCurrent();
        continue;
      }
      current += ch;
      if (escaped) {
        escaped = false;
        continue;
      }
      if (ch === '\\') {
        escaped = true;
        continue;
      }
      if (ch === '[' && !inCharClass) {
        inCharClass = true;
        continue;
      }
      if (ch === ']' && inCharClass) {
        inCharClass = false;
        continue;
      }
      if (ch === '/' && !inCharClass) {
        inRegex = false;
      }
      continue;
    }

    if (ch === ',' || ch === '，' || ch === '\r' || ch === '\n') {
      pushCurrent();
      continue;
    }

    if (ch === '/' && current.trim() === '') {
      inRegex = true;
      current = '/';
      continue;
    }

    current += ch;
  }

  pushCurrent();
  return tokens.slice(0, 50);
}

const REGEX_LITERAL_RE = /^\/(.+)\/([gimsuvy]*)$/u;

export function parseDanmakuBlockRules(raw: string): DanmakuBlockRule[] {
  const tokens = splitDanmakuRuleTokens(raw);
  const seen = new Set<string>();
  const rules: DanmakuBlockRule[] = [];

  for (const token of tokens) {
    const match = REGEX_LITERAL_RE.exec(token);
    if (match) {
      const pattern = match[1];
      const rawFlags = match[2] ?? '';
      // Strip stateful flags (g/y) so repeated `.test()` calls are deterministic
      const safeFlags = rawFlags.replace(/[gy]/g, '') || 'i';
      const dedupeKey = `re:${pattern}/${safeFlags}`;
      if (seen.has(dedupeKey)) continue;
      seen.add(dedupeKey);
      try {
        const regex = new RegExp(pattern, safeFlags);
        rules.push({ raw: token, kind: 'regex', pattern, flags: safeFlags, regex });
      } catch (err) {
        rules.push({
          raw: token,
          kind: 'regex',
          pattern,
          flags: safeFlags,
          error: err instanceof Error ? err.message : '无效正则表达式',
        });
      }
    } else {
      const lower = token.toLowerCase();
      const dedupeKey = `kw:${lower}`;
      if (seen.has(dedupeKey)) continue;
      seen.add(dedupeKey);
      rules.push({ raw: token, kind: 'keyword', pattern: lower });
    }
  }

  return rules;
}

export function compileDanmakuBlockFilter(raw: string): {
  isBlocked: (text: string) => boolean;
  rules: DanmakuBlockRule[];
  invalidCount: number;
} {
  const rules = parseDanmakuBlockRules(raw);
  const keywords: string[] = [];
  const regexes: RegExp[] = [];
  let invalidCount = 0;

  for (const rule of rules) {
    if (rule.kind === 'keyword') {
      keywords.push(rule.pattern);
    } else if (rule.regex) {
      regexes.push(rule.regex);
    } else {
      invalidCount++;
    }
  }

  if (!keywords.length && !regexes.length) {
    return { isBlocked: () => false, rules, invalidCount };
  }

  return {
    rules,
    invalidCount,
    isBlocked: (text: string) => {
      if (!text) return false;
      if (keywords.length) {
        const lower = text.toLowerCase();
        for (let i = 0; i < keywords.length; i++) {
          if (lower.includes(keywords[i])) return true;
        }
      }
      for (let i = 0; i < regexes.length; i++) {
        if (regexes[i].test(text)) return true;
      }
      return false;
    },
  };
}
