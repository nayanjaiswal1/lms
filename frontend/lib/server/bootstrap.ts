import "server-only";
import { cookies } from "next/headers";
import { unstable_rethrow } from "next/navigation";
import { apiGet } from "@/lib/server/api";
import type { AuthMeResponse } from "@/lib/server/auth";
import type { FeatureConfig } from "@/lib/server/features";
import type { ActiveLabSession } from "@/lib/labs";

interface Bootstrap {
  me?: AuthMeResponse;
  permissions?: { permissions: string[] };
  features?: FeatureConfig;
  active_lab_sessions?: ActiveLabSession[];
  org?: { name: string; logo_url: string | null; org_type: string | null };
  unavailable?: true;
}

const SHELL_INCLUDES = "permissions,features,active_lab_sessions,org";

export async function getBootstrap(): Promise<Bootstrap> {
  if (!(await cookies()).get("access_token")?.value) return {};
  try {
    return await apiGet<Bootstrap>(`/api/me?include=${SHELL_INCLUDES}`);
  } catch (err) {
    unstable_rethrow(err);
    return { unavailable: true };
  }
}
