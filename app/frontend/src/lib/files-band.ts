// Selecting with the mouse: a box drawn over the list of files takes every row it crosses. A drag that starts on what can be
// dragged (the name of a row, a row that is already selected) moves the files instead, so the box starts anywhere else.

export interface BandHandlers {
  /** A box has begun; `add` (Ctrl, Cmd or Shift held) keeps what was selected before. */
  start: (add: boolean) => void;
  /** The names the box crosses now. */
  pick: (names: string[]) => void;
}

const SLACK = 4; // a click that trembles is not a box
const EDGE = 28; // near the top or the bottom the list scrolls by itself
const STEP = 14;

export function band(node: HTMLElement, handlers: BandHandlers): { update: (h: BandHandlers) => void; destroy: () => void } {
  let h = handlers;
  let from = { x: 0, y: 0 };
  let add = false;
  let box: HTMLDivElement | null = null;
  let size = { w: 0, h: 0 };

  // a point of the screen in the coordinates of the scrolled content
  const point = (e: MouseEvent): { x: number; y: number } => {
    const r = node.getBoundingClientRect();
    return { x: e.clientX - r.left + node.scrollLeft, y: e.clientY - r.top + node.scrollTop };
  };

  function down(e: MouseEvent): void {
    if (e.button !== 0 || (e.target as Element).closest('[draggable="true"], thead, button, input, a')) return;
    const r = node.getBoundingClientRect();
    if (e.clientX > r.left + node.clientWidth || e.clientY > r.top + node.clientHeight) return; // the scroll bars
    from = point(e);
    add = e.metaKey || e.ctrlKey || e.shiftKey;
    size = { w: node.scrollWidth, h: node.scrollHeight };
    e.preventDefault(); // no selection of text
    node.focus({ preventScroll: true }); // the keys (Delete, Enter) go on working
    window.addEventListener('mousemove', move);
    window.addEventListener('mouseup', up);
  }

  function move(e: MouseEvent): void {
    if (!(e.buttons & 1)) return up(); // the button was released where the page did not hear of it
    if (!box) {
      const p = point(e);
      if (Math.abs(p.x - from.x) < SLACK && Math.abs(p.y - from.y) < SLACK) return;
      box = document.createElement('div');
      box.className = 'fm-band';
      node.appendChild(box);
      h.start(add);
    }
    const r = node.getBoundingClientRect();
    if (e.clientY > r.bottom - EDGE) node.scrollTop += STEP;
    else if (e.clientY < r.top + EDGE) node.scrollTop -= STEP;
    const to = point(e);
    const left = Math.max(0, Math.min(from.x, to.x));
    const top = Math.max(0, Math.min(from.y, to.y));
    const right = Math.min(size.w, Math.max(from.x, to.x));
    const bottom = Math.min(size.h, Math.max(from.y, to.y));
    Object.assign(box.style, { left: `${left}px`, top: `${top}px`, width: `${Math.max(0, right - left)}px`, height: `${Math.max(0, bottom - top)}px` });
    const names: string[] = [];
    for (const row of node.querySelectorAll<HTMLElement>('tr[data-name]')) {
      const rr = row.getBoundingClientRect();
      const y = rr.top - r.top + node.scrollTop;
      if (y + rr.height > top && y < bottom) names.push(row.dataset.name ?? '');
    }
    h.pick(names);
  }

  function stop(): void {
    window.removeEventListener('mousemove', move);
    window.removeEventListener('mouseup', up);
  }

  function up(): void {
    stop();
    if (!box) return;
    box.remove();
    box = null;
    // the click that follows the release would drop the selection that was just made
    const swallow = (ev: Event): void => {
      ev.stopPropagation();
      ev.preventDefault();
    };
    window.addEventListener('click', swallow, { capture: true, once: true });
    setTimeout(() => window.removeEventListener('click', swallow, true), 0);
  }

  node.addEventListener('mousedown', down);
  return {
    update: (next) => (h = next),
    destroy: () => {
      stop();
      box?.remove();
      node.removeEventListener('mousedown', down);
    },
  };
}
