---
kind: lesson
stable_key: interview-prep-45/note-feweb-machine-coding-poll-star-rating
course: interview-prep-45
section: frontend
section_title: Frontend
section_position: 12
title: 'Notes: Machine Coding: Poll Widget and Star Rating'
position: 143
estimated_minutes: 30
source:
  - knowledge/frontend/machine-coding.md
  - knowledge/frontend/interview-roadmap.md
---

"Rapid Recall and Mock Frontend Rounds" works through an autocomplete and a todo app. "React Performance" builds an optimistic update and a debounced search, and "Accessibility" covers focus management and accessible forms. This lesson adds two more machine-coding prompts that are often asked as "design and build a reusable component": an embeddable poll widget (with requirements, component design, typed props, optimistic voting and accessibility) and a star rating. It ends with a list of other common prompts and what each one actually tests.

## How to open a component-design round

Spend the first five minutes on requirements before writing code. Interviewers score this step.

1. **Functional requirements**: what the user can do.
2. **Non-functional requirements**: performance, responsiveness, accessibility, browser support, scale (number of options, number of votes).
3. **Component tree (HLD)** and **data and props (LLD)**.
4. **Edge cases**: loading, error, empty, very long text, many items.
5. Build the smallest working version, then improve it.

## Poll widget

**Functional requirements**

- Show a question and its options with vote counts and percentages.
- Vote, and remove a vote.
- Single-choice or multiple-choice mode.
- Votes are saved on the server, and a reload shows the user's own selection.
- Show a loading state while a vote request is in flight.
- Embeddable on other sites, with customizable styles.

**Non-functional requirements**: fast, responsive, accessible, works across browsers, and handles many options without the layout breaking.

**Component tree**

```text
Poll
 ├── Title (legend)
 └── Option[]
      ├── input (radio | checkbox) + label
      ├── result bar + percentage
      └── (remove vote button at the poll level)
```

**Data and props**

```ts
import type { CSSProperties } from "react";

interface PollOption { id: number; title: string; votes: number; }

interface PollProps {
  pollId: number;
  title: string;
  options: PollOption[];
  isMultiple?: boolean;
  onVote: (pollId: number, optionIds: number[]) => Promise<PollOption[]>;
  onVoteRemove: (pollId: number, optionIds: number[]) => Promise<PollOption[]>;
  styles?: Partial<Record<
    "container" | "title" | "option" | "bar" | "barFill" | "removeButton",
    CSSProperties
  >>;
}
```

The callbacks return the server's updated options, so the component never has to guess the final counts. The `styles` prop (or CSS custom properties, or `className` slots) is what makes the widget embeddable without forking it.

**Implementation**

```tsx
import { useState } from "react";

export function Poll({ pollId, title, options: initial, isMultiple = false, onVote, onVoteRemove, styles = {} }: PollProps) {
  const storageKey = `poll:${pollId}`;
  const [options, setOptions] = useState(initial);
  const [selected, setSelected] = useState<number[]>(() => {
    try { return JSON.parse(localStorage.getItem(storageKey) ?? "[]"); } catch { return []; }
  });
  const [pending, setPending] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const total = options.reduce((sum, o) => sum + o.votes, 0);
  const hasVoted = selected.length > 0;

  function persist(ids: number[]) {
    setSelected(ids);
    localStorage.setItem(storageKey, JSON.stringify(ids));
  }

  async function vote(ids: number[]) {
    const prevOptions = options;
    const prevSelected = selected;
    // Optimistic update: bump counts immediately, roll back on failure
    setOptions(options.map((o) => (ids.includes(o.id) ? { ...o, votes: o.votes + 1 } : o)));
    persist(ids);
    setPending(true);
    setError(null);
    try {
      setOptions(await onVote(pollId, ids));
    } catch {
      setOptions(prevOptions);
      persist(prevSelected);
      setError("Your vote could not be saved. Please try again.");
    } finally {
      setPending(false);
    }
  }

  async function removeVote() {
    const prevOptions = options;
    const prevSelected = selected;
    setOptions(options.map((o) => (selected.includes(o.id) ? { ...o, votes: o.votes - 1 } : o)));
    persist([]);
    setPending(true);
    try {
      setOptions(await onVoteRemove(pollId, prevSelected));
    } catch {
      setOptions(prevOptions);
      persist(prevSelected);
      setError("Could not remove your vote.");
    } finally {
      setPending(false);
    }
  }

  // Multiple choice: collect checkbox picks, submit with a button
  const [draft, setDraft] = useState<number[]>([]);

  return (
    <fieldset style={styles.container} aria-busy={pending} disabled={pending}>
      <legend style={styles.title}>{title}</legend>

      <ul className="poll-options">
        {options.map((o) => {
          const pct = total === 0 ? 0 : Math.round((o.votes / total) * 100);
          return (
            <li key={o.id} style={styles.option}>
              <label>
                <input
                  type={isMultiple ? "checkbox" : "radio"}
                  name={`poll-${pollId}`}
                  checked={hasVoted ? selected.includes(o.id) : draft.includes(o.id)}
                  disabled={hasVoted}
                  onChange={(e) => {
                    if (!isMultiple) return void vote([o.id]);
                    setDraft((d) => (e.target.checked ? [...d, o.id] : d.filter((id) => id !== o.id)));
                  }}
                />
                {o.title}
              </label>
              {hasVoted && (
                <div className="poll-bar" style={styles.bar}>
                  <div
                    className="poll-bar-fill"
                    style={{ ...styles.barFill, transform: `scaleX(${pct / 100})` }}
                  />
                  <span>{pct}% ({o.votes})</span>
                </div>
              )}
            </li>
          );
        })}
      </ul>

      {isMultiple && !hasVoted && (
        <button type="button" disabled={draft.length === 0} onClick={() => vote(draft)}>
          Vote
        </button>
      )}
      {hasVoted && (
        <button type="button" style={styles.removeButton} onClick={removeVote}>
          Remove my vote
        </button>
      )}

      <p aria-live="polite" className="visually-hidden">
        {pending ? "Saving your vote" : hasVoted ? `Vote recorded. ${total} votes total.` : ""}
      </p>
      {error && <p role="alert">{error}</p>}
    </fieldset>
  );
}
```

```css
.poll-options { max-height: 16rem; overflow-y: auto; } /* scroll past ~4 options */
.poll-bar-fill {
  transform-origin: left;
  transition: transform 300ms ease-out; /* compositor-only, no layout */
}
@media (prefers-reduced-motion: reduce) {
  .poll-bar-fill { transition: none; }
}
```

**Design decisions to say out loud**

- **Optimistic update with rollback**: the vote feels instant, and the server response replaces the guessed counts. On failure, restore both counts and the selection, then show an error.
- **Persist the selection** locally *and* on the server. Local storage only makes a reload instant; the server is the source of truth for "has this user voted". Local storage is per device and easy to clear, so never use it to prevent double voting.
- **Animate with `transform: scaleX()` instead of `width`**: transforms run on the compositor and skip layout, so many bars animating together stay smooth.
- **Disable inputs while pending** (`fieldset disabled`) so a double click cannot send two votes. The server must also be idempotent per user.
- **Scrollable list** after about four options (`max-height` + `overflow-y: auto`), so a 30-option poll does not take over the host page.

**Accessibility**: `fieldset` + `legend` groups the options under the question. Native `radio`/`checkbox` inputs inside `label`s give keyboard support for free (Tab into the group, arrow keys between radios, Space to toggle checkboxes). Use a real `<button>` for remove. An `aria-live="polite"` region announces results after voting, and `role="alert"` announces errors.

**Delivery**: publish it as an npm package for React hosts (React as a `peerDependency`). For non-React sites, offer a CDN build that mounts into a given element, or wrap the widget in a Web Component with Shadow DOM so the host page's CSS cannot break it.

## Star rating

**Requirements**: click a star to set the rating, and highlight stars up to the pointer on hover, resetting when the pointer leaves. Support controlled (`value`) and uncontrolled (`defaultValue`) use, `max` (default 5), `onChange`, `readOnly` and size/color. It must work with a keyboard and a screen reader.

Native radio inputs are the simplest accessible base: arrow keys, focus and "3 of 5" announcements all come for free.

```tsx
import { useId, useState } from "react";

interface StarRatingProps {
  value?: number;
  defaultValue?: number;
  max?: number;
  onChange?: (value: number) => void;
  readOnly?: boolean;
  size?: number;
  label?: string;
}

export function StarRating({
  value, defaultValue = 0, max = 5, onChange, readOnly = false, size = 24, label = "Rating",
}: StarRatingProps) {
  const name = useId();
  const [internal, setInternal] = useState(defaultValue);
  const [hover, setHover] = useState(0);
  const rating = value ?? internal; // controlled if value is given
  const shown = hover || rating;

  function select(n: number) {
    if (readOnly) return;
    if (value === undefined) setInternal(n);
    onChange?.(n);
  }

  if (readOnly) {
    return <span role="img" aria-label={`${label}: ${rating} out of ${max}`}>{"★".repeat(rating)}{"☆".repeat(max - rating)}</span>;
  }

  return (
    <fieldset className="stars" onMouseLeave={() => setHover(0)}>
      <legend className="visually-hidden">{label}</legend>
      {Array.from({ length: max }, (_, i) => i + 1).map((n) => (
        <label key={n} onMouseEnter={() => setHover(n)} style={{ fontSize: size }}>
          <input
            type="radio"
            className="visually-hidden"
            name={name}
            value={n}
            checked={rating === n}
            onChange={() => select(n)}
          />
          <span aria-hidden="true" className={n <= shown ? "star filled" : "star"}>★</span>
          <span className="visually-hidden">{n} {n === 1 ? "star" : "stars"}</span>
        </label>
      ))}
    </fieldset>
  );
}
```

```css
.visually-hidden {
  position: absolute; width: 1px; height: 1px; overflow: hidden;
  clip: rect(0 0 0 0); white-space: nowrap;
}
.stars label:has(input:focus-visible) { outline: 2px solid currentColor; } /* visible focus */
.star { color: #c4c4c4; cursor: pointer; }
.star.filled { color: #f5a623; }
```

**Points interviewers check**

- `hover || rating` decides what is drawn, so hover previews without changing the committed value.
- The controlled/uncontrolled split works like native inputs: if `value` is passed, the parent owns the state.
- The visually hidden input must still receive focus, so use a clip-based class, not `display: none` (which removes it from the accessibility tree and the tab order).
- **Half stars**: compare the pointer's `offsetX` with half the star's width to pick `n - 0.5` or `n`. Render the fill with a clipped overlay. For keyboard users, step by 0.5.
- A custom `div`-based version needs `role="radiogroup"`, `role="radio"` with `aria-checked` on each star, roving `tabIndex`, and arrow-key handling. That is why native radios are the better default.

## Other common prompts, and what they test

| Prompt | What it really tests |
|---|---|
| `useDebounce(value, delay)` hook | Timers, effect cleanup, stale closures |
| Searchable / multi-select dropdown | Keyboard navigation (arrows, Enter, Escape), ARIA combobox/listbox, select all, clear, loading and empty states, click-outside |
| Data table with 10k+ rows | Sorting, filtering, pagination vs virtualization, row selection, memoized derived data |
| Infinite scroll | `IntersectionObserver`, request deduplication, end-of-list state, scroll restoration |
| Modal | Focus trap, restoring focus on close, Escape to close, portals, body scroll lock, `aria-modal` |
| Tabs / accordion | ARIA tabs pattern (roving tabindex, arrow keys), `aria-expanded`, `aria-controls` |
| Autocomplete | Debounce + `AbortController` for out-of-order responses, caching, highlight matches |
| Toast system | A queue, auto-dismiss timers that pause on hover, stacking, `aria-live`, a portal, an imperative `toast()` API via context |
| File upload | Drag and drop, type and size validation, progress (`XMLHttpRequest` `upload.onprogress`), cancel, retry, chunked uploads for large files |

```knowledge-check
{ "questions": [
    { "id": "ip45-fe-feweb-poll-scalex-q1", "type": "mcq",
      "prompt": "Why animate a poll's result bars with transform: scaleX() instead of width?",
      "options": [
        {"id":"a","text":"width cannot be transitioned in CSS"},
        {"id":"b","text":"transform runs on the compositor and skips layout and paint, so many bars animating at once stay smooth"},
        {"id":"c","text":"scaleX makes the bars accessible to screen readers"},
        {"id":"d","text":"There is no difference"}
      ],
      "correct": "b",
      "explanation": "Changing width triggers layout on every frame. transform only needs compositing, which is the cheapest stage of the rendering pipeline." },
    { "id": "ip45-fe-feweb-star-hidden-q1", "type": "mcq",
      "prompt": "A star rating hides its radio inputs with display: none and draws star icons instead. What breaks?",
      "options": [
        {"id":"a","text":"Nothing, the labels still work with a keyboard"},
        {"id":"b","text":"The inputs leave the tab order and the accessibility tree, so keyboard and screen-reader users cannot rate at all; use a clip-based visually-hidden class instead"},
        {"id":"c","text":"Only the hover effect breaks"},
        {"id":"d","text":"The form will not submit on mobile"}
      ],
      "correct": "b",
      "explanation": "display: none removes the element from rendering, focus and accessibility. A visually-hidden pattern keeps it focusable and announced while not drawn." }
] }
```
