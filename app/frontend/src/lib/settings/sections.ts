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

/** What a page holds, by the keys of the texts: the search of the list finds a section by the name of a setting in it too. */
export const SETTINGS_INDEX: Record<SettingsSection, string[]> = {
  app: ['set.upd.title', 'set.upd.channel', 'set.upd.autoShort2', 'set.upd.token.title', 'set.look.osIcons', 'set.look.tags', 'set.tray.login'],
  profile: ['st.profile.name', 'st.profile.notice', 'st.profile.password.title', 'st.profile.2fa.title', 'st.recovery.title'],
  users: ['st.users.add', 'st.users.role.admin', 'st.users.role.operator', 'st.users.role.auditor', 'st.users.reset2fa'],
  devices: ['st.dev.gate', 'st.dev.approve', 'st.dev.rename'],
  access: ['aa.restrict', 'aa.mode.white', 'aa.mode.black', 'aa.test.title', 'aa.log.title', 'aa.host.interval'],
  certificates: ['st.cert.issueNew', 'st.cert.ca.issue', 'st.cert.tab.agents', 'st.cert.agents.reissue'],
  audit: ['st.audit.filter.actor', 'st.audit.filter.search', 'st.audit.title'],
  folders: ['fld.add', 'fld.search', 'fld.showServers'],
  tags: ['st.tags.new', 'st.tags.color'],
  snippets: ['st.snippets.add', 'st.snippets.command'],
  quicksupport: ['qs.files.new', 'qs.files.title', 'qs.tags.title'],
  warnings: ['st.warn.head', 'st.warn.k.cpu', 'st.warn.k.mem', 'st.warn.k.disk', 'st.warn.k.svc', 'st.warn.k.reboot', 'st.warn.k.agent', 'st.warn.k.off'],
  server: ['health.cpu', 'health.memory', 'health.disks', 'health.limits', 'health.process', 'health.connections'],
  connection: ['st.conn.agent', 'st.conn.app', 'st.conn.lim.title', 'st.conn.fp', 'st.conn.lim.terminal', 'st.conn.lim.desktop', 'st.conn.lim.assistant'],
  metrics: ['st.metrics.retention', 'st.metrics.guard', 'st.metrics.preset.eco', 'st.metrics.preset.max', 'st.metrics.disk'],
  updates: ['st.upd.srv.channel', 'st.upd.tab.cache', 'st.upd.tab.history', 'st.upd.cli.title', 'st.upd.agents.title'],
  about: ['about.licenses', 'about.source'],
};
