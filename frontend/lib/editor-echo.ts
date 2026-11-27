/**
 * Tells the editor's own typing, coming back through React, apart from a change made elsewhere
 * (reset, loaded submission). The first can arrive a keystroke late; writing it into the editor
 * would undo the newer keystrokes and throw the cursor to the end of the file.
 */
export class EditorEcho {
  private pending: string[] = [];

  /** The editor produced this value. */
  typed(value: string): void {
    this.pending.push(value);
  }

  /** Whether the editor must be overwritten with a value the parent just passed in. */
  isExternal(value: string): boolean {
    const at = this.pending.indexOf(value);
    // React may skip renders, so everything typed before the echoed value is settled too.
    this.pending = at === -1 ? [] : this.pending.slice(at + 1);
    return at === -1;
  }
}
