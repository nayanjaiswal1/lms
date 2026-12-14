import { existsSync } from 'node:fs';

if (existsSync('.env')) process.loadEnvFile('.env');

export const SIGNED_IN_ROLES = ['learner', 'staff', 'owner', 'admin', 'instructor', 'mentor'] as const;
export type SignedInRole = (typeof SIGNED_IN_ROLES)[number];
export type Role = SignedInRole | 'visitor';

export interface Credentials {
  email: string;
  password: string;
  totpSecret?: string;
}

function read(name: string): string | undefined {
  const value = process.env[name]?.trim();
  return value ? value : undefined;
}

export const env = {
  baseURL: read('BASE_URL') ?? 'https://sadhaklab.in',
  allowWrites: read('E2E_ALLOW_WRITES') === '1',
  scratchCourse: read('E2E_SCRATCH_COURSE') ?? 'docker',

  credentials(role: SignedInRole): Credentials | undefined {
    const prefix = `E2E_${role.toUpperCase()}`;
    const email = read(`${prefix}_EMAIL`);
    const password = read(`${prefix}_PASSWORD`);
    if (!email || !password) return undefined;
    return { email, password, totpSecret: read(`${prefix}_TOTP_SECRET`) };
  },

  mcp: {
    mindforge: { url: read('MCP_URL') ?? `${read('BASE_URL') ?? 'https://sadhaklab.in'}/mcp`, token: read('MCP_TOKEN') },
    basicMemory: { url: read('BM_MCP_URL'), token: read('BM_MCP_TOKEN') },
  },
} as const;

export const authFile = (role: SignedInRole): string => `.auth/${role}.json`;
