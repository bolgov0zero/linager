// The way back and forward through the folders of a panel, as the arrows of the Explorer: a new folder is added to the way and cuts
// off what lay forward; the arrows only walk along it.

export class Walk {
  private back: string[] = [];
  private fwd: string[] = [];

  /** Walked to `to` by a click, a double click or the address. */
  go(from: string, to: string): void {
    if (from === to) return;
    this.back.push(from);
    this.fwd = [];
  }
  /** The arrow back: where to go, or null. `from` is where the panel is now. */
  prev(from: string): string | null {
    const to = this.back.pop();
    if (to === undefined) return null;
    this.fwd.push(from);
    return to;
  }
  next(from: string): string | null {
    const to = this.fwd.pop();
    if (to === undefined) return null;
    this.back.push(from);
    return to;
  }
  get canBack(): boolean {
    return this.back.length > 0;
  }
  get canForward(): boolean {
    return this.fwd.length > 0;
  }
  clear(): void {
    this.back = [];
    this.fwd = [];
  }
}
