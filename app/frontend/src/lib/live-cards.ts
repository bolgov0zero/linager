// The event "metrics" carries the new measurement of a server: a card takes it from there, so that the list is not read again for
// every measurement of every server (with many servers that was a full list about once a second).
import type { Sample, ServerCard } from './api';
import type { LiveData } from './live';

/** How many CPU values the card keeps for its small chart (the server sends the same number). */
export const SPARK_LEN = 12;

/** Puts the measurement of an event into the card of its server; false when the event is not a measurement or the card is not here. */
export function applyMetrics(cards: ServerCard[], data: LiveData): boolean {
  const id = data?.server_id;
  const sample = data?.sample as Sample | undefined;
  if (typeof id !== 'string' || !sample || typeof sample.cpu !== 'number') return false;
  const card = cards.find((c) => c.id === id);
  if (!card) return false;
  // an older measurement (a late one from a buffer) does not replace a newer one
  if (card.sample && sample.ts < card.sample.ts) return true;
  card.sample = sample;
  card.spark = [...card.spark, sample.cpu].slice(-SPARK_LEN);
  return true;
}
