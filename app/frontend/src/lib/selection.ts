// The choice of several devices on the dashboard (the logic apart from the page, so that it can be tested without the
// interface): a click with Cmd or Ctrl adds or takes one, with Shift everything from the last one, and while something is
// chosen a plain click does the same as the first, so that the choice is not lost by a slip.

export interface Picking {
  picked: ReadonlySet<string>;
  anchor: string | null;
}

export interface Keys {
  metaKey?: boolean;
  ctrlKey?: boolean;
  shiftKey?: boolean;
}

/** Whether a click on a device chooses it; false: it opens the device, as always. */
export const picks = (e: Keys, chosen: number): boolean => !!(e.metaKey || e.ctrlKey || e.shiftKey) || chosen > 0;

/** The choice after a click on `id`; `order` is the devices as they stand on the page. */
export function pick(at: Picking, order: readonly string[], id: string, e: Keys): Picking {
  const picked = new Set(at.picked);
  if (e.shiftKey && at.anchor !== null) {
    const a = order.indexOf(at.anchor);
    const b = order.indexOf(id);
    if (a >= 0 && b >= 0) {
      for (const x of order.slice(Math.min(a, b), Math.max(a, b) + 1)) picked.add(x);
      return { picked, anchor: at.anchor };
    }
  }
  if (!picked.delete(id)) picked.add(id);
  return { picked, anchor: id };
}

/** A whole folder: it is taken when all of it was chosen, else added. */
export function pickAll(picked: ReadonlySet<string>, ids: readonly string[]): Set<string> {
  const next = new Set(picked);
  const all = ids.length > 0 && ids.every((i) => next.has(i));
  for (const i of ids) {
    if (all) next.delete(i);
    else next.add(i);
  }
  return next;
}
