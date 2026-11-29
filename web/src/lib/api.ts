// Thin wrapper around fetch for the QuadBoard API.

/** Thrown after an expired session: the browser is already leaving for /login. */
export class SessionExpiredError extends Error {
  constructor() {
    super("Session expired");
  }
}

/**
 * Calls the API. A 401 means the OIDC session expired: fetch cannot follow the
 * identity provider redirect, so the whole page goes through /login instead.
 */
export async function api(path: string, init?: RequestInit): Promise<Response> {
  const res = await fetch(path, {
    ...init,
    headers: { Accept: "application/json", ...(init?.headers || {}) },
  });

  if (res.status === 401) {
    window.location.assign("/login");
    throw new SessionExpiredError();
  }

  return res;
}
