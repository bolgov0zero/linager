import type { CtxItem } from './ContextMenu.svelte';
import { t } from './i18n.svelte';
import { native } from './native';

/** What the group "server" of a bar is, for the menu "more" of a bar that has no room for the group (files and manager of the computer). */
export function narrowServerItems(o: { serverId: string; name: string; nativeWindows: boolean; files: boolean; manager: boolean }): CtxItem[] {
  const out: CtxItem[] = [];
  if (o.files) out.push({ key: 'files', icon: 'folder', label: t('term.files'), onselect: () => void native.openWindow('files', o.serverId, o.name, o.nativeWindows) });
  if (o.manager) out.push({ key: 'manager', icon: 'activity', label: t('term.manager'), onselect: () => void native.openWindow('manager', o.serverId, o.name, o.nativeWindows) });
  return out;
}

/** The items of "more", the narrow bar's server tools first (a line between them and the rest). */
export function withServerItems(lead: CtxItem[], rest: CtxItem[]): CtxItem[] {
  if (lead.length === 0) return rest;
  return [...lead, ...rest.map((it, i) => (i === 0 ? { ...it, separated: true } : it))];
}
