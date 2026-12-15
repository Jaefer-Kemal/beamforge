import { auth } from './server';

/**
 * Server-side identity resolution for BeamForge API routes.
 *
 * The user ID is NEVER taken from the request body or query string for
 * authenticated users: it comes only from the Neon Auth session cookie.
 * A client-supplied ID is honoured only for the three local demo profiles,
 * and only outside production (or when explicitly enabled).
 */

export const DEMO_USER_IDS: ReadonlySet<string> = new Set(['user_alpha', 'user_beta', 'user_master']);

export function demoUsersEnabled(): boolean {
  return process.env.NODE_ENV !== 'production' || process.env.BEAMFORGE_ENABLE_DEMO_USERS === '1';
}

export type Identity =
  | { kind: 'session'; userId: string; email?: string; name?: string; image?: string }
  | { kind: 'demo'; userId: string }
  | { kind: 'anonymous' };

export async function resolveIdentity(requestedUserId?: string | null): Promise<Identity> {
  if (process.env.NEON_AUTH_BASE_URL) {
    try {
      const res: any = await auth.getSession();
      const data = res?.data ?? res;
      const user = data?.user;
      if (user?.id) {
        return {
          kind: 'session',
          userId: String(user.id),
          email: typeof user.email === 'string' ? user.email : undefined,
          name: typeof user.name === 'string' ? user.name : undefined,
          image: typeof user.image === 'string' ? user.image : undefined,
        };
      }
    } catch (err) {
      console.warn('[Auth] Session lookup failed; treating request as anonymous.');
    }
  }

  if (requestedUserId && DEMO_USER_IDS.has(requestedUserId) && demoUsersEnabled()) {
    return { kind: 'demo', userId: requestedUserId };
  }

  return { kind: 'anonymous' };
}
