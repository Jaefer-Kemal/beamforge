import { randomBytes } from 'crypto';
import { createNeonAuth } from '@neon/auth/next/server';

/**
 * Server-side Neon Auth client.
 * Provides unified server-side Better Auth methods (getSession, signIn, etc.),
 * as well as the API route proxy handler.
 *
 * The cookie secret must come from NEON_AUTH_COOKIE_SECRET. If it is missing,
 * a random per-process secret is used instead of a well-known placeholder, so
 * session cookies can never be forged with a published value. (Sessions then
 * won't survive a restart, which makes the misconfiguration visible.)
 */
function resolveCookieSecret(): string {
  const configured = process.env.NEON_AUTH_COOKIE_SECRET;
  if (configured && configured.length >= 32) return configured;
  if (process.env.NODE_ENV === 'production') {
    console.error('[Auth] NEON_AUTH_COOKIE_SECRET is missing or shorter than 32 characters; using an ephemeral secret.');
  }
  return randomBytes(32).toString('hex');
}

export const auth = createNeonAuth({
  baseUrl: process.env.NEON_AUTH_BASE_URL || 'https://auth.neon.tech',
  cookies: {
    secret: resolveCookieSecret(),
  },
});
