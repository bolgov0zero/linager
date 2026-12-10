// The sections of the Settings window, in the order of the list and in groups. An operator and an auditor only have the application
// and their own profile; the rest is for an administrator. "About" is not in the list: its button stands at the foot.
export type SettingsSection = 'app' | 'profile' | 'users' | 'access' | 'connection' | 'server' | 'metrics' | 'warnings' | 'updates' | 'audit' | 'snippets' | 'folders' | 'tags' | 'devices' | 'quicksupport' | 'certificates' | 'about';

export type SettingsGroup = 'personal' | 'security' | 'devices' | 'system';

export const SETTINGS_SECTIONS: { id: SettingsSection; group: SettingsGroup; admin: boolean; icon: string }[] = [
  { id: 'app', icon: 'sliders-horizontal', admin: false, group: 'personal' },
  { id: 'profile', icon: 'circle-user-round', admin: false, group: 'personal' },
  { id: 'users', icon: 'users', admin: true, group: 'security' },
  { id: 'devices', icon: 'smartphone', admin: true, group: 'security' },
  { id: 'access', icon: 'shield-check', admin: true, group: 'security' },
  { id: 'certificates', icon: 'key-round', admin: true, group: 'security' },
  { id: 'audit', icon: 'scroll-text', admin: true, group: 'security' },
  { id: 'folders', icon: 'folders', admin: true, group: 'devices' },
  { id: 'tags', icon: 'tag', admin: true, group: 'devices' },
  { id: 'snippets', icon: 'code', admin: true, group: 'devices' },
  { id: 'quicksupport', icon: 'life-buoy', admin: true, group: 'devices' },
  { id: 'warnings', icon: 'triangle-alert', admin: true, group: 'devices' },
  { id: 'server', icon: 'server-cog', admin: true, group: 'system' },
  { id: 'connection', icon: 'network', admin: true, group: 'system' },
  { id: 'metrics', icon: 'chart-line', admin: true, group: 'system' },
  { id: 'updates', icon: 'download', admin: true, group: 'system' },
];

/** The sections in their groups, in the order of the list; a group with nothing to show is left out. */
export function grouped<T extends { group: SettingsGroup }>(sections: T[]): { group: SettingsGroup; sections: T[] }[] {
  const out: { group: SettingsGroup; sections: T[] }[] = [];
  for (const s of sections) {
    const last = out[out.length - 1];
    if (last?.group === s.group) last.sections.push(s);
    else out.push({ group: s.group, sections: [s] });
  }
  return out;
}

export function isSection(v: string): v is SettingsSection {
  return v === 'about' || SETTINGS_SECTIONS.some((s) => s.id === v);
}
