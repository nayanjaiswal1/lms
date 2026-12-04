import { redirect } from "next/navigation";
import ROUTES from "@/lib/routes";

export default function MembersPageRedirect() {
  redirect(ROUTES.USERS);
}
