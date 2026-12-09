// The sections of the Settings window, in the order of the list. An operator and an auditor only have the application
// and their own profile; the rest is for an administrator. "About" is not in the list: its button stands at the foot.
export type SettingsSection = 'app' | 'profile' | 'users' | 'access' | 'connection' | 'server' | 'metrics' | 'warnings' | 'updates' | 'audit' | 'snippets' | 'folders' | 'tags' | 'devices' | 'quicksupport' | 'about';

export const SETTINGS_SECTIONS: { id: SettingsSection; admin: boolean; icon: string }[] = [
  { id: 'app', icon: 'sliders-horizontal', admin: false },
  { id: 'profile', icon: 'circle-user-round', admin: false },
  { id: 'users', icon: 'users', admin: true },
  { id: 'snippets', icon: 'code', admin: true },
  { id: 'folders', icon: 'folders', admin: true },
  { id: 'tags', icon: 'tag', admin: true },
  { id: 'quicksupport', icon: 'life-buoy', admin: true },
  { id: 'access', icon: 'shield-check', admin: true },
  { id: 'devices', icon: 'smartphone', admin: true },
  { id: 'connection', icon: 'network', admin: true },
  { id: 'server', icon: 'server-cog', admin: true },
  { id: 'metrics', icon: 'chart-line', admin: true },
  { id: 'warnings', icon: 'triangle-alert', admin: true },
  { id: 'updates', icon: 'download', admin: true },
  { id: 'audit', icon: 'scroll-text', admin: true },
];

export function isSection(v: string): v is SettingsSection {
  return v === 'about' || SETTINGS_SECTIONS.some((s) => s.id === v);
}
