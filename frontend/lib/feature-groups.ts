/** Mirrors backend features.Group / features.GroupMember. */
export interface FeatureGroup {
  slug: string;
  name: string;
  description: string;
  features: string[];
  member_count: number;
}

export interface FeatureGroupList {
  items: FeatureGroup[];
  /** Keys enforced on pages, API and MCP, so a group can restrict them. */
  available_features: string[];
}

export interface FeatureGroupMember {
  user_id: string;
  name: string;
  email: string;
  added_at: string;
}

export const MEMBER_PAGE = { limit: 50, max: 200 } as const;
