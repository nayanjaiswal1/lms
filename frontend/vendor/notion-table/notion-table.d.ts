export type ColorClass = '' | `t-${ColorName}` | `b-${ColorName}`;
export type ColorName =
  | 'gray'
  | 'brown'
  | 'orange'
  | 'yellow'
  | 'green'
  | 'blue'
  | 'purple'
  | 'pink'
  | 'red';

export interface Column {
  key: string;
  label?: string;
  /**
   * `image`: the value is a URL shown as a small picture, not editable.
   * `link`: the value is a URL shown as an "Open" link (new tab), not editable.
   * `select`: the value is picked from `options` in a dropdown.
   * `multiselect`: the value is a `string[]` ticked from `options` in a checkbox popover.
   * `tristate`: a checkbox that cycles through `options` on click: `options[0]` unchecked, `[1]` checked, `[2]` mixed.
   */
  type?: 'text' | 'number' | 'image' | 'link' | 'select' | 'multiselect' | 'tristate';
  /** Key of the row field (`due` | `overdue` | `ok` | `muted`) that colors the cell's text. */
  toneKey?: string;
  /** Read-only cells of this column fire `cell-click` when clicked (or Enter / Space). */
  clickable?: boolean;
  /** Key of the row field holding a URL: the cell text is shown as a link with an external-link icon (display-only). */
  href?: string;
  /** Key of the row field holding a list of {@link Avatar}s: round initials shown at the right edge of this read-only cell, next to its text. */
  avatars?: string;
  /** `tristate` only: key of the row field that names the row's checkbox for screen readers (e.g. its title). */
  nameKey?: string;
  /** `tristate` only: draw an outline star that fills when checked, instead of a box. */
  icon?: 'check' | 'star';
  /** The choices of a `select`/`multiselect`/`tristate` column. A row's value that isn't listed is still shown. */
  options?: string[];
  /** Width in px; omitted = flexible. */
  width?: number;
  /** Width in px below 640px (phones); defaults to `width`. */
  compact?: number;
  /** Text alignment; number columns are right-aligned by default. */
  align?: 'left' | 'center' | 'right';
  color?: ColorClass;
  /** Values are shown but can't be edited (e.g. computed or source columns). */
  readonly?: boolean;
}

/** A row is your own object; the table edits it in place. Its color lives under `_color`; `_detail` names a slot shown full-width under the row. */
export type Row = Record<string, unknown> & { _color?: ColorClass; _detail?: string };

export interface CellChangeDetail {
  row: Row;
  index: number;
  key: string;
  value: string | number | string[];
}
export interface RowClickDetail {
  row: Row;
  index: number;
}
export interface SelectionChangeDetail {
  rows: Row[];
  indexes: number[];
}
/** One round avatar in a cell (see `Column.avatars`). */
export interface Avatar {
  /** The letter(s) drawn in the circle. */
  initial: string;
  /** Hover text and accessible name, e.g. who it is. */
  title?: string;
  /** `outline` draws a ring instead of a filled circle. */
  variant?: 'solid' | 'outline';
}

export interface CellClickDetail {
  row: Row;
  index: number;
  key: string;
  /** The clicked cell's rectangle in viewport coordinates, to anchor a popover to. */
  rect: DOMRect;
}

export interface TableChangeDetail {
  action: 'rename' | 'color' | 'before' | 'after' | 'dup' | 'clear' | 'del' | 'move';
  target: 'row' | 'column';
  key?: string;
}

export type ChangeDetail =
  | ({ type: 'cell-change' } & CellChangeDetail)
  | ({ type: 'table-change' } & TableChangeDetail);

export declare class NotionTable extends HTMLElement {
  columns: Column[];
  rows: Row[];
  /** Mirrors the `readonly` attribute: no editing, handles or + New; rows emit `row-click`. */
  readOnly: boolean;
  /** Prefills rows added with + New / Enter on the last row. */
  newRow: (() => Row) | null;
  /** Identity field (e.g. 'id'): a duplicated row doesn't copy it, so rows without it are new. */
  rowKey: string | null;
  /** Rows picked with Ctrl/Cmd+click (toggle) or Shift+click (range from the anchor row), in table order. */
  readonly selectedRows: Row[];
  clearSelection(): void;
  addRow(data?: Row): HTMLElement;
  addEventListener(
    type: 'selection-change',
    listener: (e: CustomEvent<SelectionChangeDetail>) => void,
    options?: boolean | AddEventListenerOptions,
  ): void;
  /** A cell of a `clickable` column was clicked. */
  addEventListener(
    type: 'cell-click',
    listener: (e: CustomEvent<CellClickDetail>) => void,
    options?: boolean | AddEventListenerOptions,
  ): void;
  addEventListener(
    type: 'cell-change',
    listener: (e: CustomEvent<CellChangeDetail>) => void,
    options?: boolean | AddEventListenerOptions,
  ): void;
  /** Fired after every `cell-change` and `table-change`, with `type` saying which. */
  addEventListener(
    type: 'change',
    listener: (e: CustomEvent<ChangeDetail>) => void,
    options?: boolean | AddEventListenerOptions,
  ): void;
  addEventListener(
    type: 'row-click',
    listener: (e: CustomEvent<RowClickDetail>) => void,
    options?: boolean | AddEventListenerOptions,
  ): void;
  addEventListener(
    type: 'table-change',
    listener: (e: CustomEvent<TableChangeDetail>) => void,
    options?: boolean | AddEventListenerOptions,
  ): void;
  addEventListener(
    type: string,
    listener: EventListenerOrEventListenerObject,
    options?: boolean | AddEventListenerOptions,
  ): void;
}

declare global {
  interface HTMLElementTagNameMap {
    'notion-table': NotionTable;
  }
}
