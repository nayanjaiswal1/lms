import { redirect } from "next/navigation";
import ROUTES from "@/lib/routes";

// Discover moved into /paths ("Discover more paths"): old links and bookmarks land there.
export default function DiscoverRedirectPage() {
  redirect(ROUTES.PATHS);
}
