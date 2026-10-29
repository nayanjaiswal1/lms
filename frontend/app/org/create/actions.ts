"use server";

import { redirect } from "next/navigation";
import { cookies } from "next/headers";
import { forwardSetCookies } from "@/lib/server/set-cookie";
import { baseURL } from "@/lib/server/api";
import { authFetchWithCookies } from "@/lib/server/auth-fetch";
import ROUTES from "@/lib/routes";
import { formString } from "@/lib/form-data";

export interface CreateOrgState {
  error?: string;
  fieldErrors?: {
    name?: string;
    slug?: string;
    description?: string;
  };
}

const SLUG_RE = /^[a-z0-9][a-z0-9-]{1,61}[a-z0-9]$/;

function validateFields(
  name: string,
  slug: string,
): CreateOrgState["fieldErrors"] | null {
  const errors: CreateOrgState["fieldErrors"] = {};

  if (name.length < 2 || name.length > 100) {
    errors.name = "Name must be between 2 and 100 characters.";
  }
  if (!SLUG_RE.test(slug)) {
    errors.slug =
      "Slug must be 3–63 characters, lowercase letters, numbers, and hyphens only.";
  }

  return Object.keys(errors).length > 0 ? errors : null;
}

function getField(body: unknown, key: string): unknown {
  if (body && typeof body === "object") {
    return (body as Record<string, unknown>)[key];
  }
  return undefined;
}

function asString(value: unknown): string | undefined {
  return typeof value === "string" && value.length > 0 ? value : undefined;
}

export async function createOrgAction(
  _prev: CreateOrgState,
  formData: FormData,
): Promise<CreateOrgState> {
  const name = formString(formData, "name").trim();
  const slug = formString(formData, "slug").trim();
  const description = formString(formData, "description").trim();
  const idempotencyKey =
    formString(formData, "idempotency_key") ||
    `${Date.now()}-${Math.random().toString(36).slice(2)}`;

  const fieldErrors = validateFields(name, slug);
  if (fieldErrors) {
    return { fieldErrors };
  }

  try {
    void baseURL();
  } catch {
    return { error: "Server configuration error. Please try again later." };
  }
  const store = await cookies();
  const accessToken = store.get("access_token")?.value ?? "";
  const csrfToken = store.get("csrf_token")?.value ?? "";

  // authFetchWithCookies instead of apiAction: needs the raw Response for
  // the 409 slug-taken status check below AND for forwardSetCookies() (org
  // creation switches the caller's active org, which re-issues
  // access_token) — apiAction only returns {ok, data, error} and never
  // captures Set-Cookie.
  let response: Response;
  let body: unknown;
  try {
    const result = await authFetchWithCookies(
      "/api/orgs",
      { name, slug, description: description || null },
      {
        headers: {
          // eslint-disable-next-line no-restricted-syntax -- see comment above; raw Response required for status-code branching + forwardSetCookies.
          Cookie: `access_token=${accessToken}; csrf_token=${csrfToken}`,
          "X-CSRF-Token": csrfToken,
          "Idempotency-Key": idempotencyKey,
        },
      },
    );
    response = result.response;
    body = result.body;
  } catch {
    return { error: "Network error. Please check your connection and try again." };
  }

  if (!response.ok) {
    const msg = asString(getField(body, "error"));
    if (response.status === 409 && msg === "slug_taken") {
      return { fieldErrors: { slug: "This slug is already taken." } };
    }
    return { error: msg ?? "Something went wrong. Please try again." };
  }

  await forwardSetCookies(response.headers);
  redirect(ROUTES.ORG_SETUP);
}
