import { redirect } from "next/navigation";
import ROUTES from "@/lib/routes";

export default function AchievementsPage() {
  redirect(ROUTES.settingsProfileTab("activity"));
}
