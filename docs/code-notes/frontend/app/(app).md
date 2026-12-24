# frontend/app/(app)

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## layout.tsx

### `const blocked = me?.orgs.find((o) => isOrgBlocked(o.status));`

Every org the user belongs to is suspended or deleted: say so instead of
letting each page fail on the backend's 403. Users with another usable org
(or none, like solo learners) keep the app.

## loading.tsx

### `import { BrandLoader } from "@/components/shared/brand-loader";`

Fallback for the ~60 routes without their own loading.tsx, so a click swaps to the brand loader instead of freezing on the old page.

### `return <BrandLoader className="min-h-[70dvh]" size="lg" />;`

Shorter than the window: this one sits under the top bar, where the root loader's full height would scroll.

## loading

The root `app/loading.tsx` (a full-screen brand spinner) was removed: it flashed on every hard navigation
while the app layout resolved (QA #816). Route groups ship hand-authored skeletons instead; courses/[slug]
and the lesson route have their own, so a lesson no longer shows the catalog skeleton.
