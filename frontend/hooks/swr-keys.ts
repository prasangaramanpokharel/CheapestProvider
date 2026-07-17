// SWR key helpers. Keys are auth-scoped: the token is the first element so a
// login/logout naturally re-keys the cache. Returning null when there is no
// token makes useSWR skip the request (conditional fetching), replacing the
// old `if (!token) return` guards in components.
export function authKey(
  token: string | null,
  ...parts: (string | number | undefined)[]
): [string, ...(string | number | undefined)[]] | null {
  return token ? [token, ...parts] : null
}
