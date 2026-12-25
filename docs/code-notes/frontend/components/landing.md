# frontend/components/landing

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## landing-audience-tabs.tsx

### `export function LandingAudienceTabs({ audience, className }: LandingAudienceTabsProps) {`

Individual/org segmented control. One markup for the desktop header slot and the
phone row under the header, so both look the same. Tabs are equal-width and
min-h-11 on phones (44px tap target); compact from md up.

The header lives in the shared (landing) layout and stays mounted when you switch
pages, so the active pill (a shared layoutId) slides from one tab to the other.
Each instance gets its own layoutId, otherwise the hidden desktop copy and the
phone copy would fight over one pill. The header sits outside the page's motion
config, so this component carries its own MotionConfig: with prefers-reduced-motion
the pill jumps instead of sliding.

## landing-capture-mock.tsx

### `export function CaptureMock() {`

Illustrative capture flow: three inputs, a connector that draws once, then a note and a flashcard.

## landing-connector-mock.tsx

### `interface Scenario {`

Illustrative chat with the student's own Claude/ChatGPT through the AI Connector (MCP).
Loops two scenarios: a question, then an action that writes into the account.

## landing-content.ts

### `{ icon: Binary, label: "Algorithm visualizer", description: "Step through an algorithm ...`

The visualizer only ships code samples (sorting, searching, recursion, stack, queue), so the description stays generic.

## landing-courses.tsx

### `const COURSE_ART = [`

Each artwork matches a course theme; a course that fits none gets a stable pick by slug.

## landing-cta-buttons.tsx

### `export function LandingCtaButtons({ primaryCta, secondaryCta, className }: LandingCtaBu...`

Primary + optional secondary CTA pair shared by the hero and the closing CTA.
Phones: stacked, full-width, equal buttons. sm+: side by side, auto width.

## landing-features.tsx

### `href?: string;`

Makes the whole card a link.

### `export function LandingFeatures({ title, subtitle, items, id = "features", visual }: La...`

Bento of small cards: tinted icon chip, title, one line.

## landing-footer.tsx

### `export function LandingFooter() {`

Apple-style sitemap footer: brand on the left, three link columns, copyright rule underneath.
Phones: brand on top, columns stacked with 44px tap targets.

## landing-header-auto.tsx

### `export function LandingHeaderAuto() {`

Picks the audience and anchor links from the URL so one header instance serves both landing pages.

## landing-header.tsx

### `export function LandingHeader({ audience, navLinks }: LandingHeaderProps) {`

Frosted bar in the Apple style: slim, translucent, anchor links centred, one primary action.
Phones: brand + actions on the first row, audience switch and anchor links on a scrollable second row.

### `<BrandMark nameClassName="sr-only sm:not-sr-only" />`

Glyph-only below sm so the row never scrolls sideways at 360px.

## landing-hero-stage.tsx

### `export function LandingHeroStage({`

Brand-tinted hero: pill link, bold H1 with the last sentence in the brand colour, two CTAs,
one trust line, then the product mock overlapped by a small static chip.
H1 and body carry no entrance animation so the LCP text paints immediately.

## landing-loop-mock.tsx

### `const NODES = [`

Illustrative learning loop: a track draws once, lighting each step as the stroke passes it.
Node order follows the stroke direction (clockwise from the top-left).

## landing-loop.tsx

### `const SLOT = [`

Steps follow the loop clockwise from the top-left, so each caption sits beside its node on sm+.

### `export function LandingLoop({ eyebrow, title, body, steps }: LandingLoopProps) {`

Phones: the SVG is hidden and the steps become a railed vertical list. sm+: SVG above a 4-column caption row.

## landing-mockups.tsx

### `const FLASHCARD_RATINGS = [`

Illustrative product panels for the landing scenes. Static markup only: they
show what a review session, a mentor booking and interview prep look
like, not live data, so they stay aria-hidden and non-interactive.

## landing-motion.tsx

### `export function LandingMotionConfig({ children }: { children: ReactNode }) {`

Wraps the whole landing page once so every Reveal/Stagger animation below
respects the OS-level reduced-motion setting without each call site
having to opt in — framer-motion's own equivalent of globals.css's
`@media (prefers-reduced-motion: reduce)` transition override.

### `export function Reveal({ children, className, direction = "up", delay = 0, id }: Reveal...`

Scroll-triggered fade/slide-in, once per element. `.card-interactive`
already owns hover lift — this only owns entrance, so the two never
fight over transform.

### `export function Stagger({ children, className }: { children: ReactNode; className?: str...`

Children (StaggerItem) appear one after another once the group scrolls into view.

### `export function Float({ children, className, delay = 0 }: { children: ReactNode; classN...`

Endless gentle bob; offset the delay per item so a group never moves in lockstep. Reduced motion is handled by LandingMotionConfig.

## landing-pricing.tsx

### `emphasis: "enabled" | "highlighted";`

"enabled": emphasise the tier that can be bought now; "highlighted": follow the tier's highlighted flag.

## landing-roadmap-mock.tsx

### `const NODES = [`

Illustrative AI roadmap: a path that draws itself across four phases, nodes lighting up in turn.

## landing-scene.tsx

### `const TONE: Record<SceneTone, { panel: string; text: string; body: string; eyebrow: str...`

ink is always dark: its text column re-points the tokens with the `dark` class, so
text-foreground / text-primary / text-ai resolve to their dark-theme values on the dark panel.

### `ai?: boolean;`

AI content uses the cyan accent instead of amber.

### `reverse?: boolean;`

Visual on the left, text on the right (from lg up). Phones always stack the visual under the text.

## landing-stage.tsx

### `export function LandingStage({ children }: { children: ReactNode }) {`

Product stage under the hero: starts slightly small and tilted back, then
settles flat as it scrolls into view. MotionConfig's reducedMotion ("user")
in LandingMotionConfig turns the transform off for those who opt out.

## landing-terminal-mock.tsx

### `animated?: boolean;`

Reveal the lines one by one when scrolled into view (once). Off for the hero so LCP stays calm.

## org-assessment-mock.tsx

### `const RULES = [`

Proctored test setup and the auto-graded result. Mirrors ProctoringConfig in
backend/internal/assessment/models.go. Sits on the always-dark ink panel, so it uses terminal tokens.

## org-landing-content.ts

### `export const ORG_STATS = [`

Every claim below is checked against docs/orgs.md, docs/rbac.md, docs/session-booking.md,
docs/wiki.md, docs/anonymous.md, backend/internal/assessment and the org_starter pricing seed.

### `export const ROLE_MATRIX: readonly { label: string; roles: readonly OrgRole[] }[] = [`

From the system role permission lists in docs/rbac.md (seed data).

## org-members-mock.tsx

### `const MEMBERS = [`

Hero stage: what an org admin sees on the members page. Illustrative, static, aria-hidden.

## org-product-mocks.tsx

### `const CHAT = [`

Illustrative product panels for the org scenes. Static markup, aria-hidden.

## org-roles-mock.tsx

### `export function OrgRolesMock() {`

Permission matrix: each tick pops in once, row by row, when scrolled into view.
With reduced motion every tick starts in its final state.

## landing-content.ts, org-landing-content.ts

`practiceTiles`, `faqs`, `orgScenes`, `orgTiles` and `orgFaqs` take the ids of the plans on sale, so "not on sale yet" goes away on its own when a plan can be bought. With an empty set the text is the one from before subscriptions.

## landing-pricing.tsx

The landing page is cached and does not know the visitor's country, so it shows the offers of rules without a country. `/billing` and checkout use the real country.
