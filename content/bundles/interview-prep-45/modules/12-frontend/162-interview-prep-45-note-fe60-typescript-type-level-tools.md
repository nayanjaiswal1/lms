---
kind: lesson
stable_key: interview-prep-45/note-fe60-typescript-type-level-tools
course: interview-prep-45
section: frontend
section_title: Frontend
section_position: 12
title: 'Notes: TypeScript Type-Level Tools for React Code'
position: 162
estimated_minutes: 30
source:
  - learning/interview-prep-60days/day40-typescript-react.md
  - learning/interview-prep-60days/day41-rest-day-react-review.md
---

TypeScript for React covers typing props, generic components, the everyday utility types, event handler types, a type-safe `fetch` boundary and discriminated unions. This lesson covers the next layer, which comes up when an interviewer asks you to type something harder or asks how a built-in type works: `keyof` constraints, a table whose column renderers get the right value type, narrowing tools beyond `switch`, exhaustiveness checks, mapped and conditional types (how `Partial` and `ReturnType` are built), `satisfies`, template literal types, module augmentation, typing a polymorphic button, refs, Context, and what `strict` does and doesn't turn on.

## keyof and indexed access

`keyof T` is the union of `T`'s property names. `T[K]` is the type of the property `K`. Together they let a function accept only real keys and return the matching value type:

```ts
function getProperty<T, K extends keyof T>(obj: T, key: K): T[K] {
  return obj[key];
}

const user = { id: 1, name: 'Asha', active: true };
const n = getProperty(user, 'name');   // string
const a = getProperty(user, 'active'); // boolean
getProperty(user, 'email');            // error: '"email"' is not assignable to '"id" | "name" | "active"'
```

`K extends keyof T` is a **generic constraint**. Without it, `obj[key]` would not type-check, and a typo in a key would only fail at runtime.

## A table whose columns know their value types

A common live-coding task is a generic table. The obvious column type is too loose:

```ts
// Loose: render receives T[keyof T], the union of ALL value types.
interface LooseColumn<T> {
  key: keyof T;
  header: string;
  render?: (value: T[keyof T], row: T) => React.ReactNode;
}
```

With a `User` of `{ id: number; name: string; active: boolean }`, the `active` column's `render` receives `number | string | boolean`, so you have to cast. A mapped type fixes that. It builds one column type per key and then takes the union of those types:

```tsx
type Column<T> = {
  [K in keyof T]: {
    key: K;
    header: string;
    render?: (value: T[K], row: T) => React.ReactNode;
  };
}[keyof T];

interface TableProps<T> {
  rows: T[];
  columns: Column<T>[];
  getRowKey: (row: T) => string | number;
  onRowClick?: (row: T) => void;
}

function DataTable<T>({ rows, columns, getRowKey, onRowClick }: TableProps<T>) {
  if (rows.length === 0) return <p>No data</p>;
  return (
    <table>
      <thead>
        <tr>{columns.map((c) => <th key={String(c.key)}>{c.header}</th>)}</tr>
      </thead>
      <tbody>
        {rows.map((row) => (
          <tr key={getRowKey(row)} onClick={() => onRowClick?.(row)}>
            {columns.map((c) => (
              <td key={String(c.key)}>
                {/* Inside the generic body, c is a union of every column type,
                    so TypeScript can't link c.render to row[c.key]. This one
                    cast stays inside the component; callers never need one. */}
                {c.render
                  ? (c.render as (v: unknown, r: T) => React.ReactNode)(row[c.key], row)
                  : String(row[c.key] ?? '')}
              </td>
            ))}
          </tr>
        ))}
      </tbody>
    </table>
  );
}

interface User { id: number; name: string; active: boolean }

const columns: Column<User>[] = [
  { key: 'name', header: 'Name' },
  { key: 'active', header: 'Status', render: (v) => (v ? 'Active' : 'Inactive') }, // v: boolean
  { key: 'id', header: 'ID', render: (v) => v.toFixed(0) },                        // v: number
];
```

The `{ ... }[keyof T]` trick (a mapped type that is immediately indexed by all its keys) is worth remembering. It turns "one object type per key" into a union, and each member keeps the correct link between `key` and `render`'s value type. `String(c.key)` is there because `keyof T` can include `number` and `symbol` keys.

## Narrowing beyond switch

TypeScript narrows a union inside any branch whose condition it understands:

| Tool | Narrows | Example |
|---|---|---|
| `typeof` | primitives | `typeof v === 'string'` |
| `instanceof` | class instances | `err instanceof Error` |
| `in` | object shapes | `'href' in props` |
| equality on a literal field | discriminated unions | `state.status === 'error'` |
| truthiness / `!= null` | removes `null` / `undefined` | `if (ref.current)` |
| user-defined type guard | anything you can check at runtime | `isUser(x)` |
| assertion function | narrows the rest of the scope | `assertIsDefined(x)` |

The last two are what you write yourself, usually at a trust boundary such as parsed JSON:

```ts
interface User { id: number; name: string }

// Type guard: the return type `x is User` tells the compiler what `true` means.
function isUser(x: unknown): x is User {
  return (
    typeof x === 'object' && x !== null &&
    'id' in x && typeof x.id === 'number' &&
    'name' in x && typeof x.name === 'string'
  );
}

// Assertion function: throws instead of returning false.
function assertIsDefined<T>(value: T, msg = 'Expected a value'): asserts value is NonNullable<T> {
  if (value === null || value === undefined) throw new Error(msg);
}

const data: unknown = JSON.parse(raw);
if (isUser(data)) data.name.toUpperCase(); // data: User here

const el = document.getElementById('root');
assertIsDefined(el);
el.append('ready');                         // el: HTMLElement from here on
```

A type guard is only as honest as its body. If `isUser` returns `true` for the wrong shape, the compiler believes it. For anything complex, a schema library (Zod) is safer, because it derives the type from the same code that validates.

## Exhaustiveness with never

When you `switch` over a discriminated union, make the compiler tell you when someone adds a new variant and forgets to handle it:

```ts
type Shape =
  | { kind: 'circle'; r: number }
  | { kind: 'rect'; w: number; h: number };

function assertNever(x: never): never {
  throw new Error(`Unhandled variant: ${JSON.stringify(x)}`);
}

function area(s: Shape): number {
  switch (s.kind) {
    case 'circle': return Math.PI * s.r ** 2;
    case 'rect': return s.w * s.h;
    default: return assertNever(s); // s is `never` only if every case is handled
  }
}
```

Add `{ kind: 'triangle'; ... }` to `Shape`, and `assertNever(s)` stops compiling, because `s` is now the triangle type, not `never`. The error points straight at the switch you forgot.

## unknown vs any, and caught errors

- `any` switches checking off in both directions. You can call anything on it and pass it anywhere, and it spreads silently into everything it touches.
- `unknown` accepts any value, but you can't *use* it until you narrow it. That forces the runtime check that should be there anyway.

With `strict` on (TypeScript 4.4+), a `catch` variable is `unknown`, because JavaScript can throw anything, including strings and plain objects:

```ts
function errorMessage(err: unknown): string {
  if (err instanceof Error) return err.message;
  if (typeof err === 'string') return err;
  return 'Unexpected error';
}

try { await save(); } catch (err) { setError(errorMessage(err)); }
```

## Returning a tuple from a custom hook

```ts
function useToggle(initial = false) {
  const [on, setOn] = useState(initial);
  const toggle = useCallback(() => setOn((v) => !v), []);
  return [on, toggle] as const; // readonly [boolean, () => void]
}
```

Without `as const` (or an explicit return type `[boolean, () => void]`), TypeScript infers `(boolean | (() => void))[]`. That's an array where every element could be either type, so `const [isOpen, toggle] = useToggle()` gives two union-typed variables and `toggle()` fails to type-check.

## How the built-in utility types are built

Mapped types loop over keys. Modifiers can be added or removed with `+` / `-`:

```ts
type MyPartial<T>  = { [K in keyof T]?: T[K] };
type MyRequired<T> = { [K in keyof T]-?: T[K] };          // -? removes optionality
type MyReadonly<T> = { readonly [K in keyof T]: T[K] };
type Mutable<T>    = { -readonly [K in keyof T]: T[K] };  // not built in, handy for tests
type MyPick<T, K extends keyof T> = { [P in K]: T[P] };
type MyOmit<T, K extends keyof any> = MyPick<T, Exclude<keyof T, K>>;
```

Conditional types choose a type based on a test, and `infer` captures part of the type being tested:

```ts
type MyReturnType<F> = F extends (...args: any[]) => infer R ? R : never;
type MyParameters<F> = F extends (...args: infer P) => any ? P : never;
type MyNonNullable<T> = T extends null | undefined ? never : T; // distributes over unions
```

These compose well on async functions you don't own:

```ts
async function fetchUser(id: number) { /* ... */ return { id, name: 'x' }; }

type FetchUserArgs = Parameters<typeof fetchUser>;          // [id: number]
type FetchedUser = Awaited<ReturnType<typeof fetchUser>>;   // { id: number; name: string }
```

`Awaited` unwraps promises recursively, so `Awaited<Promise<Promise<number>>>` is `number`. Two related built-ins: `Extract<T, U>` keeps the union members of `T` that are assignable to `U`, and `Exclude<T, U>` removes them.

## satisfies: check without widening

A type annotation replaces the inferred type with the declared one. `satisfies` (TypeScript 4.9+) checks the value against a type but keeps the precise inferred type:

```ts
type Palette = Record<string, string | [number, number, number]>;

const annotated: Palette = { red: [255, 0, 0], blue: '#0000ff' };
annotated.red.map(String); // error: red is string | [number, number, number]

const checked = { red: [255, 0, 0], blue: '#0000ff' } satisfies Palette;
checked.red.map(String);    // OK: red is [number, number, number]
checked.blue.toUpperCase(); // OK: blue is string
checked.green;              // error: green doesn't exist. Annotating would have allowed any string key.
```

Use it for config objects, route tables and lookup maps, where you want both validation and exact keys.

## Template literal types

String types can be built from other string types:

```ts
type DomEvent = 'click' | 'focus' | 'blur';
type HandlerName = `on${Capitalize<DomEvent>}`; // 'onClick' | 'onFocus' | 'onBlur'

type Size = 'sm' | 'md' | 'lg';
type Tone = 'primary' | 'danger';
type ButtonClass = `btn-${Tone}-${Size}`;        // all 6 combinations
```

## Declaration merging and module augmentation

Interfaces with the same name in the same scope merge, and a `type` alias can't do this. That's how you add fields to types you don't own:

```ts
// globals.d.ts
export {};
declare global {
  interface Window {
    analytics?: { track(event: string, props?: Record<string, unknown>): void };
  }
}

// Now window.analytics?.track('signup') type-checks everywhere.
```

Library theming uses the same mechanism. A component library declares an empty `interface Theme {}`, and you augment it with your design tokens.

## A button that can be a link: a props union

"Type a `Button` that renders `<a>` when it has an `href` and `<button>` otherwise, with the right attributes for each." Use a discriminant prop so TypeScript can narrow:

```tsx
type ButtonProps =
  | ({ as?: 'button'; href?: never } & React.ButtonHTMLAttributes<HTMLButtonElement>)
  | ({ as: 'a'; href: string } & React.AnchorHTMLAttributes<HTMLAnchorElement>);

function Button(props: ButtonProps) {
  if (props.as === 'a') {
    const { as: _as, ...anchorProps } = props; // narrowed: href is required here
    return <a {...anchorProps} />;
  }
  const { as: _as, ...buttonProps } = props;
  return <button type="button" {...buttonProps} />;
}

<Button onClick={save}>Save</Button>;              // OK
<Button as="a" href="/docs">Docs</Button>;         // OK
<Button as="a">Docs</Button>;                      // error: href is missing
<Button href="/docs">Docs</Button>;                // error: href is `never` on the button variant
```

The `href?: never` line matters. Without it, `href` exists on *some* member of the union, so TypeScript's excess-property check doesn't flag it, and `<Button href="/docs">` quietly compiles as a `<button>` that drops the link.

## Refs, wrapped native elements and Context

```tsx
// Accept every native <input> prop, plus your own:
type InputProps = React.ComponentPropsWithoutRef<'input'> & { label: string };

// React 18: forwardRef<RefType, PropsType>
const TextField = React.forwardRef<HTMLInputElement, InputProps>(function TextField(
  { label, id, ...rest }, ref,
) {
  return (<><label htmlFor={id}>{label}</label><input id={id} ref={ref} {...rest} /></>);
});

// React 19: ref is an ordinary prop on function components, so forwardRef is no longer needed.
function TextField19({ label, ref, ...rest }: InputProps & { ref?: React.Ref<HTMLInputElement> }) {
  return <input aria-label={label} ref={ref} {...rest} />;
}
```

For Context, use `undefined` as the default and a hook that throws outside the provider. Then consumers never see `undefined`:

```tsx
interface ThemeValue { theme: 'light' | 'dark'; toggle: () => void }
const ThemeContext = React.createContext<ThemeValue | undefined>(undefined);

export function useTheme(): ThemeValue {
  const ctx = React.useContext(ThemeContext);
  if (!ctx) throw new Error('useTheme must be used inside <ThemeProvider>');
  return ctx;
}
```

On `React.FC`: older advice says to avoid it because it adds an implicit `children` prop. That was removed in the React 18 type definitions. The reason left to prefer plain function declarations is that `React.FC` can't express a generic component like `DataTable<T>` above.

## What strict does and doesn't turn on

`"strict": true` turns on a family of checks, including `noImplicitAny`, `strictNullChecks`, `strictFunctionTypes`, `strictBindCallApply`, `strictPropertyInitialization`, `noImplicitThis`, `alwaysStrict` and `useUnknownInCatchVariables`. `strictNullChecks` alone removes most "cannot read property of undefined" crashes, because `null` and `undefined` must be handled before use.

Two useful flags are **not** part of `strict`, so you have to enable them yourself:

```json
{
  "compilerOptions": {
    "strict": true,
    "noUncheckedIndexedAccess": true,
    "exactOptionalPropertyTypes": true
  }
}
```

- `noUncheckedIndexedAccess`: `arr[i]` and `record[key]` become `T | undefined`, because an index can be out of range or a key can be missing.
- `exactOptionalPropertyTypes`: `{ name?: string }` means the property may be *absent*. Explicitly assigning `name: undefined` becomes an error unless the type says `string | undefined`.

```knowledge-check
{ "questions": [
    { "id": "ip45-fe60-ts-mappedunion-q1", "type": "mcq",
      "prompt": "Why is `type Column<T> = { [K in keyof T]: { key: K; render?: (v: T[K]) => ReactNode } }[keyof T]` better than `{ key: keyof T; render?: (v: T[keyof T]) => ReactNode }`?",
      "options": [
        {"id":"a","text":"It compiles faster"},
        {"id":"b","text":"It produces a union with one member per key, so each column's render receives the exact value type for its own key instead of the union of every property type"},
        {"id":"c","text":"It allows keys that are not in T"},
        {"id":"d","text":"It makes render required"}
      ],
      "correct": "b",
      "explanation": "Indexing the mapped type by [keyof T] turns 'one object type per key' into a union. Each member links key K to T[K], so a boolean column's render gets a boolean, not number | string | boolean." },
    { "id": "ip45-fe60-ts-never-q1", "type": "mcq",
      "prompt": "A switch over a discriminated union ends with `default: return assertNever(s)`. A new variant is added to the union but not to the switch. What happens?",
      "options": [
        {"id":"a","text":"Nothing until the new variant reaches the code at runtime"},
        {"id":"b","text":"A compile error: in the default branch, s now has the new variant's type, which is not assignable to never"},
        {"id":"c","text":"TypeScript adds the missing case automatically"},
        {"id":"d","text":"The switch returns undefined for the new variant"}
      ],
      "correct": "b",
      "explanation": "s narrows to never only when every variant has been handled. An unhandled variant reaches default with its real type, and passing that to a parameter of type never fails to compile." },
    { "id": "ip45-fe60-ts-satisfies-q1", "type": "mcq",
      "prompt": "What does `const routes = { home: '/', user: '/users/:id' } satisfies Record<string, string>` give you that `const routes: Record<string, string> = {...}` doesn't?",
      "options": [
        {"id":"a","text":"Runtime validation of the values"},
        {"id":"b","text":"The object is still checked against Record<string, string>, but routes keeps its exact keys, so routes.hmoe is a compile error instead of being allowed as 'any string key'"},
        {"id":"c","text":"The values become readonly"},
        {"id":"d","text":"Nothing, they are equivalent"}
      ],
      "correct": "b",
      "explanation": "An annotation widens the variable to the annotated type, where every string key is valid. satisfies validates against the type but keeps the inferred type, so typos in keys are still caught." },
    { "id": "ip45-fe60-ts-strict-q1", "type": "mcq",
      "prompt": "With only `\"strict\": true`, what is the type of `items[5]` when items is `string[]`?",
      "options": [
        {"id":"a","text":"string | undefined"},
        {"id":"b","text":"string, because noUncheckedIndexedAccess is not part of strict and has to be enabled separately"},
        {"id":"c","text":"unknown"},
        {"id":"d","text":"never"}
      ],
      "correct": "b",
      "explanation": "strict does not include noUncheckedIndexedAccess. Without it, indexing a string[] is typed as string even though the index may be out of range." }
] }
```
