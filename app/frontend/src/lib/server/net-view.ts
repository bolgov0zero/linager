// The network of a server, Linux and Windows in one shape: the passport of the main connection and the other interfaces.
import type { WinAdapter } from '../api';

export interface NetFact {
  icon: string;
  label: string;
  lines: string[];
  sub?: string;
  /** A button of this fact alone (the DNS of Linux). */
  onedit?: () => void;
}

export interface NetRow {
  key: string;
  name: string;
  desc: string;
  up: boolean;
  address: string;
  mode: string;
  /** The last column: the traffic or the speed. */
  last: string;
  mark?: string;
}

export const firstAddress = (list: readonly string[]): string => (list.length ? `${list[0]}${list.length > 1 ? ` +${list.length - 1}` : ''}` : '');

export const hasGateway = (g: string): boolean => !!g && g !== '0.0.0.0';

/** The adapter a Windows computer talks through: up and with a gateway (a physical one first), else any that is up, else the first. */
export function mainAdapter(list: readonly WinAdapter[]): WinAdapter | null {
  return list.find((a) => a.up && !a.virtual && hasGateway(a.gateway)) ?? list.find((a) => a.up && hasGateway(a.gateway)) ?? list.find((a) => a.up) ?? list[0] ?? null;
}
