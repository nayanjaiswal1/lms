import { redirect } from "next/navigation";
import ROUTES from "@/lib/routes";

export default function PlatformWorkersRedirect() {
  redirect(ROUTES.PLATFORM_JOBS);
}
