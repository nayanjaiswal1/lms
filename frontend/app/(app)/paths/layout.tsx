// ponytail: exists only so server actions can `revalidatePath(ROUTES.PATHS, "layout")`
// and refresh whichever /paths/[slug] page is currently mounted, not just the list.
// Not a shared <main>/page-container wrapper: paths/new and paths/join/[slug] use
// the narrower page-container-sm, so each page under here sets its own container.
export default function PathsLayout({ children }: { children: React.ReactNode }) {
  return children;
}
