// How the units of a server are grouped and named in the list of the services, Linux and Windows alike.
export type ServiceGroup = 'failed' | 'running' | 'stopped';
export const SERVICE_GROUPS: readonly ServiceGroup[] = ['failed', 'running', 'stopped'];

/** A unit that is on its way up or down stays with the running ones. */
export function serviceGroup(active: string): ServiceGroup {
  if (active === 'failed') return 'failed';
  return active === 'active' || active === 'activating' || active === 'reloading' || active === 'deactivating' ? 'running' : 'stopped';
}

/** The key of the word for the start at boot; '' for a value that is shown as it is. */
export function autostartKey(enabled: string): string {
  if (enabled === 'enabled' || enabled === 'enabled-runtime') return 'svc.auto.on';
  if (enabled === 'disabled') return 'svc.auto.off';
  if (enabled === 'static') return 'svc.auto.demand';
  return enabled === 'masked' || enabled === 'masked-runtime' ? 'svc.auto.masked' : '';
}
