import { createHash, createHmac, timingSafeEqual } from 'crypto';

/**
 * Verification of the orchestrator's signed verdict tokens.
 *
 * The orchestrator signs a "passed" result only when it actually graded the
 * learner's files in an isolated process. The token is
 *     base64url(claimsJSON) + "." + base64url(HMAC-SHA256(key, base64url(claimsJSON)))
 * with claims { v, ex, st, sc, fh, iat, exp }. See
 * services/orchestrator/internal/sandbox/verdict.go for the signing side.
 *
 * The web app accepts `passed` for a submission only when the token is valid,
 * unexpired, names the same exercise and was made for exactly these files.
 */

export const VERDICT_KEY_MIN_LENGTH = 32;

export type VerdictCheck =
  | { ok: true }
  | { ok: false; reason: 'no_key' | 'missing' | 'malformed' | 'bad_signature' | 'expired' | 'wrong_exercise' | 'wrong_files' | 'not_passed' };

/** SHA-256 over files sorted by path: `path\0content\0` for each. Mirrors FilesHash in Go. */
export function filesHash(files: Record<string, string>): string {
  const h = createHash('sha256');
  for (const path of Object.keys(files).sort()) {
    h.update(path, 'utf8');
    h.update('\0');
    h.update(files[path], 'utf8');
    h.update('\0');
  }
  return h.digest('hex');
}

export function verdictKey(): string | null {
  const k = process.env.BEAMFORGE_VERDICT_KEY || '';
  return k.length >= VERDICT_KEY_MIN_LENGTH ? k : null;
}

function b64url(buf: Buffer): string {
  return buf.toString('base64').replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, '');
}

export function verifyVerdictToken(
  token: unknown,
  exerciseId: string,
  files: Record<string, string>,
  key: string | null = verdictKey(),
  nowSeconds: number = Math.floor(Date.now() / 1000),
): VerdictCheck {
  if (!key) return { ok: false, reason: 'no_key' };
  if (typeof token !== 'string' || token.length === 0) return { ok: false, reason: 'missing' };
  if (token.length > 2048) return { ok: false, reason: 'malformed' };

  const parts = token.split('.');
  if (parts.length !== 2 || !parts[0] || !parts[1]) return { ok: false, reason: 'malformed' };

  const expected = b64url(createHmac('sha256', key).update(parts[0]).digest());
  const a = Buffer.from(parts[1]);
  const b = Buffer.from(expected);
  if (a.length !== b.length || !timingSafeEqual(a, b)) return { ok: false, reason: 'bad_signature' };

  let claims: any;
  try {
    claims = JSON.parse(Buffer.from(parts[0].replace(/-/g, '+').replace(/_/g, '/'), 'base64').toString('utf8'));
  } catch {
    return { ok: false, reason: 'malformed' };
  }
  if (!claims || claims.v !== 1) return { ok: false, reason: 'malformed' };
  if (claims.st !== 'passed' || claims.sc !== 100) return { ok: false, reason: 'not_passed' };
  if (typeof claims.exp !== 'number' || claims.exp < nowSeconds) return { ok: false, reason: 'expired' };
  if (claims.ex !== exerciseId) return { ok: false, reason: 'wrong_exercise' };
  if (claims.fh !== filesHash(files)) return { ok: false, reason: 'wrong_files' };
  return { ok: true };
}

/**
 * Decide whether a submission may be recorded as passed.
 * - Key configured: a valid token is required, always.
 * - No key, production: fail closed (nothing is accepted as passed).
 * - No key, development: accepted, so local work does not need the orchestrator's key.
 */
export function mayRecordPass(
  token: unknown,
  exerciseId: string,
  files: Record<string, string>,
): VerdictCheck {
  const key = verdictKey();
  if (!key) {
    if (process.env.NODE_ENV === 'production') return { ok: false, reason: 'no_key' };
    return { ok: true };
  }
  return verifyVerdictToken(token, exerciseId, files, key);
}
