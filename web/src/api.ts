import { Code, ConnectError, createClient, type Client, type Interceptor } from "@connectrpc/connect";
import { createConnectTransport } from "@connectrpc/connect-web";
import { LifeService } from "./gen/cestlavie/v1/life_pb";
import { vi } from "./i18n";

const TOKEN_KEY = "cestlavie.token";

/** The API contract the UI uses; tests substitute a fake. */
type LifeClient = Client<typeof LifeService>;
type ShareApi = Pick<LifeClient, "createLifeShare" | "getSharedLife" | "replaySharedLife" | "getHelpLines">;
export type Api = Omit<LifeClient, keyof ShareApi>;
export type AccountSession = { signedIn: boolean; providers: Array<"google" | "discord" | "fake">; csrf?: string; email?: string };
export type GameApi = Api & ShareApi & {
  session: () => Promise<AccountSession>;
  signIn: (provider: AccountSession["providers"][number]) => Promise<void>;
  signOut: () => Promise<void>;
};

type SessionLookup = { result: Promise<AccountSession>; controller: AbortController; pending: boolean };

function accountIdentity(session: AccountSession, guestToken: string | null): string | null {
  return session.signedIn ? `cookie:${session.csrf ?? ""}` : guestToken;
}

/** Why a request failed, as the player is told it. */
type Failure = keyof typeof vi.failure | "session";

/** The account lookup (/auth/session) failed; `failure` says why, so the player is not told "account" for a lost
 *  connection or a restarting server. */
class SessionError extends ConnectError {
  constructor(readonly failure: Failure) {
    super(failure === "session" ? vi.account.sessionFailed : vi.failure[failure], Code.Unavailable);
  }
}

/** ConnectError's own `Symbol.hasInstance` makes every ConnectError pass `instanceof SessionError`: check the field. */
function sessionFailure(error: unknown): Failure | undefined {
  return error instanceof SessionError && typeof error.failure === "string" ? error.failure : undefined;
}

/** A fetch that never reached the server rejects with a TypeError ("Failed to fetch", "Load failed", …). */
function unreachable(error: unknown): boolean {
  if (error instanceof TypeError) return true;
  if (error instanceof ConnectError) return error.cause instanceof TypeError;
  return false;
}

function httpFailure(status: number): Failure {
  // Cloudflare answers 502–504 (and 520–524) while the server restarts during a deploy.
  if (status === 502 || status === 503 || status === 504 || (status >= 520 && status <= 524)) return "restarting";
  return status >= 500 ? "server" : "session";
}

function failureOf(error: Error): Failure | undefined {
  const session = sessionFailure(error);
  if (session) return session;
  if (!navigator.onLine || unreachable(error)) return "network";
  switch (ConnectError.from(error).code) {
    case Code.Unavailable:
    case Code.DeadlineExceeded:
      return "restarting";
    case Code.Internal:
      return "server";
    case Code.Aborted:
      return "stale";
    case Code.FailedPrecondition:
      // The server says "stale decision_no" when another tab moved the Soul on; any other refusal (a closed Soul, a
      // Soul that no longer replays) is not cured by reloading.
      return ConnectError.from(error).rawMessage.startsWith("stale") ? "stale" : "closed";
    case Code.NotFound:
      return "notFound";
    case Code.Unauthenticated:
    case Code.PermissionDenied:
      return "signedOut";
    default:
      return undefined;
  }
}

/** The Soul moved on elsewhere (another tab answered first): reading it again is the cure, not an error to show. */
export function isStale(error: Error): boolean {
  return failureOf(error) === "stale";
}

/** The text a failed request shows: its cause when the cause is known, else the action's own `fallback`. */
export function playerError(error: Error, fallback: string): string {
  // The server refuses a new Soul once the account holds the most running Souls (rpc.MaxRunningSouls), and any
  // public or row-creating call made too often from one address (rpc.perMinute).
  const exhausted = ConnectError.from(error);
  if (exhausted.code === Code.ResourceExhausted) return exhausted.rawMessage.startsWith("rate_limited") ? vi.rateLimited : vi.soulLimit;
  const failure = failureOf(error);
  if (failure === "session") return vi.account.sessionFailed;
  return failure ? vi.failure[failure] : fallback;
}

const sessionRetryMs = [400, 1_500];
const pause = (ms: number, signal: AbortSignal) => new Promise<void>((resolve, reject) => {
  const timer = setTimeout(resolve, ms);
  signal.addEventListener("abort", () => {
    clearTimeout(timer);
    reject(signal.reason);
  }, { once: true });
});

/** A fresh device token: 64 hex characters from the browser's random source. */
function newDeviceToken(): string {
  const raw = crypto.getRandomValues(new Uint8Array(32));
  return Array.from(raw, (b) => b.toString(16).padStart(2, "0")).join("");
}

function isAuthRejection(code: Code): boolean {
  return code === Code.PermissionDenied || code === Code.Unauthenticated;
}

/**
 * Guest account: the device token lives in localStorage and is made on first use. The server keys the account
 * by it, so a reload (or a restart of the server) reaches the same Souls.
 */
export function createApi(baseUrl = "/", onSession?: (session: AccountSession, identityChanged: boolean) => void) {
  const endpoint = (path: string) => new URL(path, new URL(baseUrl, window.location.href));
  let account: AccountSession | undefined;
  let identity: string | null | undefined;
  let latestLookup: SessionLookup | undefined;
  const storedToken = () => localStorage.getItem(TOKEN_KEY);
  const discardToken = (token: string | null) => {
    if (token !== null && token === storedToken()) localStorage.removeItem(TOKEN_KEY);
  };
  const publishSession = (current: AccountSession) => {
    const nextIdentity = accountIdentity(current, storedToken());
    const changed = identity !== undefined && identity !== nextIdentity;
    identity = nextIdentity;
    onSession?.(current, changed);
  };
  // A lost connection or a restarting server is retried a couple of times before the lookup fails.
  const fetchSession = async (signal: AbortSignal): Promise<AccountSession> => {
    for (let attempt = 0; ; attempt++) {
      let failure: Failure;
      try {
        const response = await fetch(endpoint("/auth/session"), { credentials: "same-origin", signal });
        if (response.ok) return await response.json() as AccountSession;
        failure = httpFailure(response.status);
      } catch (error) {
        if (signal.aborted) throw error;
        failure = unreachable(error) ? "network" : "session";
      }
      if (failure === "session" || attempt >= sessionRetryMs.length) throw new SessionError(failure);
      await pause(sessionRetryMs[attempt]!, signal);
    }
  };
  const refreshSession = (): Promise<AccountSession> => {
    const tokenAtLookup = storedToken();
    const previous = latestLookup;
    const controller = new AbortController();
    // Explicit refreshes start after the event that made the previous result stale.
    const request: SessionLookup = {
      pending: true,
      controller,
      result: fetchSession(controller.signal).then((current) => {
        if (latestLookup && latestLookup !== request) return latestLookup.result;
        if (tokenAtLookup !== storedToken()) return refreshSession();
        if (current.signedIn) discardToken(tokenAtLookup);
        account = current;
        publishSession(current);
        return current;
      }, (error: unknown) => {
        if (latestLookup && latestLookup !== request) return latestLookup.result;
        account = undefined;
        throw sessionFailure(error) ? error : new SessionError(unreachable(error) ? "network" : "session");
      }).finally(() => {
        request.pending = false;
      }),
    };
    latestLookup = request;
    if (previous?.pending) previous.controller.abort();
    return request.result;
  };
  const session = () => {
    if (latestLookup?.pending) return latestLookup.result;
    if (account && storedToken() === (account.signedIn ? null : identity)) return Promise.resolve(account);
    return refreshSession();
  };

  const withToken: Interceptor = (next) => async (req) => {
    if (req.method.name === "GetSharedLife" || req.method.name === "CreateGuestSoul" || req.method.name === "GetHelpLines") return next(req);
    const authenticate = async () => {
      const current = await ensureAccount();
      const token = current.signedIn ? null : storedToken();
      const header = new Headers(req.header);
      if (current.csrf) header.set("X-CSRF-Token", current.csrf);
      if (token) header.set("Authorization", `Bearer ${token}`);
      return { header, token, owner: accountIdentity(current, token) };
    };
    const send = async ({ header, token, owner }: Awaited<ReturnType<typeof authenticate>>) => {
      const response = await next({ ...req, header });
      const createsLife = req.method.name === "StartLife" || req.method.name === "ReplaySharedLife";
      // A completed creation may be opened by an App that mounted after this request was sent.
      if (createsLife && (owner !== identity || token !== storedToken())) {
        throw new ConnectError("account changed", Code.Canceled);
      }
      return response;
    };
    for (let retried = false; ; retried = true) {
      const credentials = await authenticate();
      try {
        return await send(credentials);
      } catch (error) {
        const code = ConnectError.from(error).code;
        if (!isAuthRejection(code)) throw error;
        if (code === Code.Unauthenticated) discardToken(credentials.token);
        // The last rejection still invalidates the local session.
        await refreshSession();
        if (retried) throw error;
      }
    }
  };
  const client = createClient(LifeService, createConnectTransport({ baseUrl, interceptors: [withToken] }));
  let pendingGuest: Promise<void> | undefined;
  const ensureAccount = async () => {
    const current = await session();
    if (current.signedIn || storedToken()) return current;
    pendingGuest ??= (async () => {
      const request = { deviceToken: newDeviceToken() };
      for (let attempt = 0; attempt < 2; attempt++) {
        try {
          const guest = await client.createGuestSoul(request);
          if (account?.signedIn || storedToken()) return;
          localStorage.setItem(TOKEN_KEY, guest.token);
          // Provisioning is the first use of a guest identity.
          identity = guest.token;
          return;
        } catch (error) {
          if (!isAuthRejection(ConnectError.from(error).code)) throw error;
          // Another tab can change the session before either attempt.
          const refreshed = await refreshSession();
          if (refreshed.signedIn || storedToken()) return;
          if (attempt === 1) throw error;
        }
      }
    })().finally(() => {
      pendingGuest = undefined;
    });
    await pendingGuest;
    return session();
  };
  const startSignIn = (provider: AccountSession["providers"][number], token: string | null) =>
    fetch(endpoint(`/auth/${provider}/start`), {
      method: "POST",
      credentials: "same-origin",
      headers: { Authorization: `Bearer ${token ?? ""}` },
    });
  const signIn: GameApi["signIn"] = async (provider) => {
    if ((await ensureAccount()).signedIn) return;
    const token = storedToken();
    let response = await startSignIn(provider, token);
    if (response.status === 401) {
      discardToken(token);
      await refreshSession();
      if ((await ensureAccount()).signedIn) return;
      response = await startSignIn(provider, storedToken());
    }
    if (!response.ok) throw new Error("sign-in unavailable");
    const { url } = await response.json() as { url: string };
    window.location.assign(url);
  };
  const signOut: GameApi["signOut"] = async () => {
    const current = await refreshSession();
    if (!current.signedIn) return;
    const response = await fetch(endpoint("/auth/sign-out"), {
      method: "POST",
      credentials: "same-origin",
      headers: { "X-CSRF-Token": current.csrf ?? "" },
    });
    if (!response.ok) throw new Error("sign-out unavailable");
    window.history.replaceState(null, "", "/");
    window.location.reload();
  };
  return { ...client, session, refreshSession, signIn, signOut };
}
