# 0008. Account ownership and sessions

## Decision

An account owns many Souls. The existing `souls` table identifies accounts and each `lives` row stores one Soul's entire action log. Keep those table names and IDs. Existing guest devices continue to use the bearer token they already hold, which keeps their saves accessible without changing browser credentials.

OAuth identities are keyed by provider and subject. An identity's first sign-in upgrades the guest in place when one is present. Later sign-ins use the existing account and transfer the guest's Souls to it. Resolve ownership and retire the guest token in the same transaction. Keep retired token hashes reserved so a returning device cannot recreate a guest using a consumed token. Coordinate creation of new Souls with ownership changes.

Use the authorization code flow with browser-bound, expiring, single-use state. Store an opaque, revocable session on the server and send its credential in an HttpOnly, Secure, SameSite=Lax cookie. Mutating RPCs require a session-bound CSRF token when authenticated by cookie. Sign-out revokes the session. Google and Discord are configured independently from environment credentials. The fake provider is compiled only with the `dev` tag.

Serve the web app, `/auth` and ConnectRPC on the same public origin. Set `PUBLIC_ORIGIN` to that HTTPS origin in production and register `/auth/google/callback` or `/auth/discord/callback` there with the provider. Each provider uses its own pair of environment variables (`GOOGLE_CLIENT_ID` and `GOOGLE_CLIENT_SECRET`, or `DISCORD_CLIENT_ID` and `DISCORD_CLIENT_SECRET`).

An opaque share ID authorizes reading one Life of one Soul. Keep the selected Life's birth parameters, content version and Chronicle record with the share. Replay the original Soul up to that Life when the content version matches. The saved Chronicle serves as the fallback when content changes. Playing from the link creates a new Soul with the same Life seed and birth year and an empty action log.
