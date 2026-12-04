import type { BlockChain, BlockRef, RecipeSpec } from "@/lib/labs/builder/types";

export function withBlock(spec: RecipeSpec, versionId: string, replaceVersionIds: readonly string[] = []): RecipeSpec {
  const drop = new Set(replaceVersionIds);
  return { ...spec, blocks: [...spec.blocks.filter((b) => !drop.has(b.block_version_id)), { block_version_id: versionId }] };
}

export function withoutBlock(spec: RecipeSpec, versionId: string, blockKey?: string): RecipeSpec {
  return {
    ...spec,
    blocks: spec.blocks
      .filter((b) => b.block_version_id !== versionId)
      .map((b): BlockRef => (blockKey && b.chain?.after === blockKey ? { ...b, chain: undefined } : b)),
  };
}

function withRefField<K extends "pool" | "chain">(spec: RecipeSpec, versionId: string, key: K, value: BlockRef[K] | undefined): RecipeSpec {
  return { ...spec, blocks: spec.blocks.map((b): BlockRef => (b.block_version_id === versionId ? { ...b, [key]: value } : b)) };
}

export function withPool(spec: RecipeSpec, versionId: string, pool: string | undefined): RecipeSpec {
  return withRefField(spec, versionId, "pool", pool);
}

export function withChain(spec: RecipeSpec, versionId: string, chain: BlockChain | undefined): RecipeSpec {
  return withRefField(spec, versionId, "chain", chain);
}

export function withVersion(spec: RecipeSpec, fromVersionId: string, toVersionId: string): RecipeSpec {
  return {
    ...spec,
    blocks: spec.blocks.map((b): BlockRef => (b.block_version_id === fromVersionId ? { ...b, block_version_id: toVersionId } : b)),
  };
}

export function refOf(spec: RecipeSpec, versionId: string): BlockRef | undefined {
  return spec.blocks.find((b) => b.block_version_id === versionId);
}

export function withParam(spec: RecipeSpec, versionId: string, name: string, value: unknown): RecipeSpec {
  return {
    ...spec,
    blocks: spec.blocks.map((b): BlockRef => {
      if (b.block_version_id !== versionId) return b;
      const params = Object.fromEntries(Object.entries(b.params ?? {}).filter(([k]) => k !== name));
      if (value !== undefined) params[name] = value;
      return { ...b, params: Object.keys(params).length > 0 ? params : undefined };
    }),
  };
}

export function paramsOf(spec: RecipeSpec, versionId: string): Record<string, unknown> {
  return spec.blocks.find((b) => b.block_version_id === versionId)?.params ?? {};
}
