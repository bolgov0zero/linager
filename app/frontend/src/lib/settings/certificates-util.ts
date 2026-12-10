// What the page of the certificates derives from the answer of the server: who is not ready for a new server certificate,
// who has not moved to it yet, and who still holds a certificate of the replaced CA.

export interface CertAgent { id: string; name: string; os: string; version: string; online: boolean; ready: boolean; not_after: string | null; ca: number; server_generation: number }
export interface CertClient { id: number; login: string; name: string; platform: string; version: string; ready: boolean; last_seen: string; server_generation: number }
export interface CertState {
  server: { generation: number; issued: string; not_after: string; fingerprint: string; fingerprint_alt: string };
  ca: { generation: number; issued: string; not_after: string; previous: boolean };
  min_version: string;
  agents: CertAgent[];
  clients: CertClient[];
}

/** After a replacement: connected with the certificate shown now. Before the first one everybody is. */
export const moved = (s: CertState, x: { server_generation: number }): boolean => s.server.generation === 1 || x.server_generation >= s.server.generation;

/** The agents and the applications that cannot follow a replacement yet. */
export const notReady = (s: CertState): { agents: CertAgent[]; clients: CertClient[] } => ({
  agents: s.agents.filter((a) => !a.ready),
  clients: s.clients.filter((c) => !c.ready),
});

/** The agents and the applications that have not connected since the last replacement. */
export const behind = (s: CertState): { agents: CertAgent[]; clients: CertClient[] } => ({
  agents: s.agents.filter((a) => !moved(s, a)),
  clients: s.clients.filter((c) => !moved(s, c)),
});

/** Whether the agent holds a certificate of the CA that signs now. */
export const hasNewCA = (s: CertState, a: CertAgent): boolean => a.ca >= s.ca.generation;

/** An agent the page points at: not ready, behind the new certificate, or still with the replaced CA. */
export const needsAttention = (s: CertState, a: CertAgent): boolean => !a.ready || !moved(s, a) || (s.ca.previous && !hasNewCA(s, a));
