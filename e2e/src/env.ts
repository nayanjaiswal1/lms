import { existsSync } from 'node:fs';
import { fileURLToPath } from 'node:url';

const ROOT = fileURLToPath(new URL('..', import.meta.url));
const ENV_FILE = `${ROOT}.env`;
if (existsSync(ENV_FILE)) process.loadEnvFile(ENV_FILE);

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
  allowWrites: read('E2E_ALLOW_WRITES') === '1' || process.env.npm_lifecycle_event === 'test:writes',
  scratchCourse: read('E2E_SCRATCH_COURSE') ?? 'docker',

  credentials(role: SignedInRole): Credentials | undefined {
    const prefix = `E2E_${role.toUpperCase()}`;
    const email = read(`${prefix}_EMAIL`);
    const password = read(`${prefix}_PASSWORD`);
    if (!email || !password) return undefined;
    return { email, password, totpSecret: read(`${prefix}_TOTP_SECRET`) };
  },

  mcp: {
    mindforge: { url: read('MCP_URL') ?? new URL('/mcp', read('BASE_URL') ?? 'https://sadhaklab.in').href, token: read('MCP_TOKEN') },
    basicMemory: { url: read('BM_MCP_URL'), token: read('BM_MCP_TOKEN') },
  },
} as const;

const siteKey = new URL(env.baseURL).host.replace(/[^a-z0-9.-]/gi, '_');
export const authFile = (role: SignedInRole): string => `${ROOT}.auth/${siteKey}/${role}.json`;
