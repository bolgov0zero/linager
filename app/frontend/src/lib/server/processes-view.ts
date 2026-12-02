// The processes of a server grouped by the program they run, with the load of the whole program.
import type { ProcessInfo } from '../api';

export type ProcessSort = 'cpu' | 'mem' | 'name';

export interface ProcessGroup {
  /** The name the group is known by (lower case on Windows, where names differ only in case). */
  key: string;
  name: string;
  /** The user of all of them, or '' when they run as different users. */
  user: string;
  cpu: number;
  mem: number;
  rss: number;
  procs: ProcessInfo[];
}

const base = (path: string): string => path.split(/[\\/]/).pop() || path;

/** The program of a command line: `"C:\x\app.exe" -v` is "app.exe", `postgres: checkpointer` is "postgres". */
export function programName(cmd: string, windows: boolean): string {
  const s = cmd.trim();
  if (!s) return cmd;
  if (windows) {
    if (s.startsWith('"')) {
      const end = s.indexOf('"', 1);
      return base(end > 0 ? s.slice(1, end) : s.slice(1));
    }
    // a path with spaces and no quotes ends at ".exe"; a bare name ("System Idle Process") is whole
    const exe = /^(.*?\.exe)(\s|$)/i.exec(s);
    if (exe) return base(exe[1] ?? s);
    // without ".exe" a path or options tell where the name ends
    return s.includes('\\') || /\s[-/]/.test(s) ? base(s.split(/\s+/)[0] ?? s) : s;
  }
  // a kernel thread, "kworker/0:1H-events": the family
  if (/^[a-z_]+\/\d/i.test(s)) return s.slice(0, s.indexOf('/'));
  const first = s.split(/\s+/)[0] ?? s;
  if (first.startsWith('/') || first.startsWith('./')) return base(first).replace(/:$/, '');
  // "nginx: worker process", "sshd: user [priv]", a login shell "-bash"
  return first.replace(/:$/, '').replace(/^-(?=\w)/, '') || first;
}

export function groupProcesses(list: readonly ProcessInfo[], windows: boolean, sort: ProcessSort): ProcessGroup[] {
  const groups = new Map<string, ProcessGroup>();
  for (const p of list) {
    const name = programName(p.cmd, windows);
    const key = windows ? name.toLowerCase() : name;
    let g = groups.get(key);
    if (!g) groups.set(key, (g = { key, name, user: p.user, cpu: 0, mem: 0, rss: 0, procs: [] }));
    else if (g.user !== p.user) g.user = '';
    g.cpu += p.cpu;
    g.mem += p.mem_pct;
    g.rss += p.rss;
    g.procs.push(p);
  }
  const byName = (a: ProcessGroup, b: ProcessGroup): number => a.name.localeCompare(b.name, undefined, { sensitivity: 'base' });
  const out = [...groups.values()];
  out.sort((a, b) => (sort === 'cpu' ? b.cpu - a.cpu : sort === 'mem' ? b.rss - a.rss : 0) || byName(a, b));
  for (const g of out) g.procs.sort((a, b) => (sort === 'cpu' ? b.cpu - a.cpu : sort === 'mem' ? b.rss - a.rss : 0) || a.pid - b.pid);
  return out;
}
