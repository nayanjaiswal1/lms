import { apiGet } from "@/lib/server/api";
import type { LibraryItemPage } from "@/lib/library/types";

export async function getLibraryItems(): Promise<LibraryItemPage> {
  return apiGet<LibraryItemPage>("/api/library");
}
