// Who is signed in: the role and, for an operator, the modules that were given. The server decides what is allowed, but the
// interface does not offer what would be refused (the buttons of an administrator, the tabs of modules that were not given).
import type { Role, Session } from './api';
import { subscribeLive } from './live.ts';

export const me = $state<{ role: Role; modules: string[]; devices: boolean }>({ role: 'admin', modules: [], devices: true });

export function setMe(s: Session | null): void {
  me.role = s?.role ?? 'admin';
  me.modules = s?.modules ?? [];
  me.devices = s?.devices ?? true; // an older server has no sections to take away
}

/**
 * Keeps `me` as the server has it while the interface is open: an administrator may change the role and the access of the person who
 * is signed in. The server says so on the stream of events; what the stream missed is asked for when it comes back, and when the
 * window is looked at again. `ask` is the call "who am I"; `changed` gets its answer.
 */
export function watchMe(ask: () => Promise<Session>, changed: (s: Session) => void): () => void {
  let stopped = false;
  const read = (): void =>
    void ask().then(
      (s) => {
        if (stopped) return;
        setMe(s);
        changed(s);
      },
      () => undefined, // a session that ended is told by the next call that needs it
    );
  const stopLive = subscribeLive(read, ['access', 'reconnect']);
  window.addEventListener('focus', read);
  return () => {
    stopped = true;
    stopLive();
    window.removeEventListener('focus', read);
  };
}

export const isAdmin = (): boolean => me.role === 'admin';
/** An administrator has every module, an operator the ones given, an auditor none. */
export const hasModule = (m: string): boolean => me.role === 'admin' || (me.role === 'operator' && me.modules.includes(m));

/** The Devices section: everybody but an operator it was not given to. */
export const hasDevices = (): boolean => me.role !== 'operator' || me.devices;
/**
 * The sections of the top bar, in its order. The section "Resources" (adding and editing them) is the administrator's: an
 * operator opens the ones given in the Console. An auditor only looks at Devices.
 */
export const sections = (): ('console' | 'dash' | 'web')[] =>
  me.role === 'admin' ? ['console', 'dash', 'web'] : me.role === 'auditor' ? ['dash'] : me.devices ? ['console', 'dash'] : ['console'];
/** The manager window has at least one tab for this person. */
export const canManage = (): boolean => ['processes', 'services', 'users', 'security'].some((m) => hasModule(m));

/** The Assistant has two ways to open: to control the computer (the module "assistant") and only to watch it ("assistant_view"). */
export const canControlAssistant = (): boolean => hasModule('assistant');
export const canWatchAssistant = (): boolean => hasModule('assistant_view');
export const canAssistant = (): boolean => canControlAssistant() || canWatchAssistant();

/** The agent module that backs a tab of the server page; the tabs that are not listed (overview, metrics) are always shown. */
const TAB_MODULE: Record<string, string> = {
  terminal: 'terminal', desktop: 'desktop', assistant: 'assistant', manage: 'assistant', files: 'files', disk: 'disk',
  services: 'services', network: 'network', firewall: 'firewall', security: 'security', users: 'users', docker: 'docker', virt: 'virt',
  updates: 'apt', processes: 'processes', programs: 'programs', logs: 'logs',
};

/**
 * Whether a tab is offered: for the modules the agent reports and for the rights of the person. An empty list of the agent's
 * modules means an old agent that did not report them: everything stays except what needs the module to be reported.
 */
export function tabVisible(key: string, agentModules: readonly string[]): boolean {
  const module = TAB_MODULE[key];
  if (!module) return true;
  // Windows Update and the updates of macOS have agent modules of their own behind the same tab
  if (key === 'updates' && (agentModules.includes('winupdate') || agentModules.includes('macupdate')) && hasModule('apt')) return true;
  // the Assistant is offered to the one who controls and to the one who only watches; the tab "Management" is for the first
  if (key === 'assistant' ? !canAssistant() : !hasModule(module)) return false;
  if (agentModules.length === 0) return !['virt', 'docker', 'security', 'disk', 'users', 'assistant', 'programs', 'manage'].includes(key);
  return agentModules.includes(module);
}

/** Devices that wait for an administrator's decision (the mark on the button of the settings, the toast). */
export const devs = $state({ pending: 0 });
