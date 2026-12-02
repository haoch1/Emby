import { errorMessage, type Preferences } from '../../lib/api';
import { appStore } from '../../lib/stores/app.svelte';
import { themeStore } from '../../lib/stores/theme.svelte';

export function save<K extends keyof Preferences>(key: K, value: Preferences[K]) {
  return themeStore.set(key, value).catch((err) => appStore.showToast(errorMessage(err), 'error'));
}

export const conversions = [
  ['off', '保留原文'],
  ['s2t', '简体转繁体'],
  ['t2s', '繁体转简体'],
] as const;
