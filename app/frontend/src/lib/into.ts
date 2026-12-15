// A Svelte action that moves an element into another one (the bar of a window): the tools of a tab are drawn in the bar of the manager
// window, and stay where they are written when there is no bar (the same tab on the page of a server).
export function into(node: HTMLElement, target: HTMLElement | null | undefined): { update: (t: HTMLElement | null | undefined) => void; destroy: () => void } {
  const move = (t: HTMLElement | null | undefined): void => {
    if (t && node.parentElement !== t) t.appendChild(node);
  };
  move(target);
  return { update: move, destroy: () => node.remove() };
}
