// How many connections each open TCP tab carries now: closing a tab with connections is asked first.
export const tcpLive = $state<Record<number, number>>({});
