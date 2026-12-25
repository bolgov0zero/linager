/** Known audit action keys. Each one has an `st.audit.action.<key>` translation; other keys are shown raw. */
export const KNOWN_ACTIONS: ReadonlySet<string> = new Set([
  'auth.login', 'auth.logout', 'auth.totp.enable', 'auth.totp.disable', 'auth.recovery.regenerate',
  'user.create', 'user.rename', 'user.disable', 'user.enable', 'user.notify', 'user.delete', 'user.password.change', 'user.password.reset', 'user.2fa.reset',
  'security.session.terminate',
  'hostuser.add', 'hostuser.update', 'hostuser.delete', 'hostuser.password', 'hostuser.kill',
  'snippet.create', 'snippet.update', 'snippet.delete', 'snippet.order', 'snippet.run',
  'enroll.approve', 'enroll.reject', 'server.rename', 'server.delete', 'server.reboot',
  'server.migrate.start', 'server.migrate.cancel', 'server.migrate.done', 'server.migrate.expect', 'server.migrate.arrived',
  'service.start', 'service.stop', 'service.restart', 'service.enable', 'service.disable', 'service.ignore', 'service.unignore',
  'process.kill',
  'files.write', 'files.mkdir', 'files.create', 'files.delete', 'files.upload', 'files.download', 'files.rename', 'files.chmod', 'files.chown', 'files.copy', 'files.move', 'files.relay', 'files.zip', 'files.compress', 'files.extract',
  'network.apply', 'network.config.apply', 'network.confirm', 'network.rollback', 'network.draft.save', 'network.draft.reset',
  'firewall.apply', 'firewall.confirm', 'firewall.rollback', 'firewall.draft.save', 'firewall.draft.reset',
  'docker.container.start', 'docker.container.stop', 'docker.container.restart', 'docker.container.remove', 'docker.container.edit',
  'docker.image.remove', 'docker.ignore', 'docker.unignore', 'apt.ignore', 'apt.unignore',
  'update.check', 'update.channel', 'update.prefetch', 'update.cache.prune', 'update.server', 'update.agents', 'update.agents.stop',
  'stream.open', 'stream.close',
  'desktop.open', 'desktop.close', 'desktop.files', 'desktop.enable', 'desktop.disable',
  'assistant.open', 'assistant.close', 'assistant.settings', 'assistant.operators', 'assistant.sas', 'connection.limits',
  'metrics.export', 'metrics.retention', 'metrics.guard.drop', 'metrics.guard.pause', 'metrics.guard.resume',
  'dashboard.add', 'dashboard.remove', 'dashboard.reorder',
  'group.create', 'group.rename', 'group.delete', 'group.assign', 'group.move',
  'access.update', 'access.retention', 'access.reset',
  'connection.update', 'connection.close_old', 'connection.name',
  'cert.server.replace', 'cert.ca.replace', 'cert.ca.remove', 'cert.agent.reissue',
  'device.request', 'device.approve', 'device.deny', 'device.remove', 'device.label', 'device.gate.on', 'device.gate.off',
  'assistant.type', 'assistant.message', 'assistant.reply', 'assistant.drop', 'terminal.drop', 'terminal.history', 'disk.scan', 'disk.clean', 'docker.check', 'group.reorder', 'join.create', 'join.revoke', 'network.dns', 'server.note', 'server.tags', 'tag.create', 'tag.rename', 'tag.color', 'tag.delete', 'appaccess.update', 'user.access', 'user.role.restored', 'user.password_reset', 'security.fail2ban.ban', 'security.fail2ban.unban', 'security.fail2ban.settings', 'security.key.remove', 'ssh.check', 'ssh.install', 'enroll.join', 'win.users.add', 'win.users.update', 'win.users.passwd', 'win.users.delete', 'win.users.logoff', 'win.network.apply', 'win.network.rollback',
  'quicksupport.connect', 'quicksupport.disconnect', 'quicksupport.file.create', 'quicksupport.file.update', 'quicksupport.file.download', 'quicksupport.file.revoke', 'quicksupport.file.delete', 'quicksupport.elevate', 'quicksupport.access', 'quicksupport.tag.create', 'quicksupport.tag.update', 'quicksupport.tag.delete',
  'web.create', 'web.update', 'web.delete', 'web.move', 'web.open', 'web.close', 'server.proxy', 'server.autorun',
  'health.settings', 'health.problem', 'health.recovered', 'warnings.settings',
  'virt.machine.start', 'virt.machine.shutdown', 'virt.machine.reboot', 'virt.machine.stop', 'virt.machine.reset', 'virt.machine.resume', 'virt.machine.pause', 'virt.machine.save',
  'virt.snapshot.create', 'virt.snapshot.rollback', 'virt.snapshot.delete',
]);

export interface Option {
  value: string;
  key: string;
}

/** Action group filter. The value is sent as the `action` parameter. */
export const ACTION_GROUPS: Option[] = [
  { value: '', key: 'st.audit.filter.all' },
  { value: 'auth.', key: 'st.audit.group.auth' },
  { value: 'user.', key: 'st.audit.group.users' },
  { value: 'snippet.', key: 'st.audit.group.snippets' },
  { value: 'security.', key: 'st.audit.group.security' },
  { value: 'hostuser.', key: 'st.audit.group.hostusers' },
  { value: 'enroll.,server.', key: 'st.audit.group.servers' },
  { value: 'network.', key: 'st.audit.group.network' },
  { value: 'firewall.', key: 'st.audit.group.firewall' },
  { value: 'files.', key: 'st.audit.group.files' },
  { value: 'service.', key: 'st.audit.group.services' },
  { value: 'stream.,terminal.', key: 'st.audit.group.stream' },
  { value: 'desktop.', key: 'st.audit.group.desktop' },
  { value: 'assistant.', key: 'st.audit.group.assistant' },
  { value: 'web.', key: 'st.audit.group.web' },
  { value: 'quicksupport.', key: 'st.audit.group.quicksupport' },
  { value: 'update.', key: 'st.audit.group.updates' },
  { value: 'docker.', key: 'st.audit.group.docker' },
  { value: 'virt.', key: 'st.audit.group.virt' },
  { value: 'health.', key: 'st.audit.group.health' },
  { value: 'warnings.', key: 'st.audit.group.warnings' },
  { value: 'process.', key: 'st.audit.group.process' },
  { value: 'metrics.', key: 'st.audit.group.metrics' },
  { value: 'dashboard.', key: 'st.audit.group.dashboard' },
  { value: 'access.,cert.', key: 'st.audit.group.access' },
  { value: 'connection.', key: 'st.audit.group.connection' },
  { value: 'device.', key: 'st.audit.group.devices' },
];

/** Result filter. Denial results (bad_key, locked, rate_limited) are all shown as "denied". */
export const RESULT_OPTIONS: Option[] = [
  { value: '', key: 'st.audit.filter.all' },
  { value: 'ok', key: 'st.audit.result.ok' },
  { value: 'failed', key: 'st.audit.result.failed' },
  { value: 'bad_key', key: 'st.audit.result.denied' },
  { value: 'locked', key: 'st.audit.result.denied' },
  { value: 'rate_limited', key: 'st.audit.result.denied' },
];
