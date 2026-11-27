import { createClient, type Client, type Interceptor } from "@connectrpc/connect";
import { createConnectTransport } from "@connectrpc/connect-web";
import { LifeService } from "./gen/cestlavie/v1/life_pb";

const TOKEN_KEY = "cestlavie.token";

/** The API contract the UI uses; tests substitute a fake. */
type LifeClient = Client<typeof LifeService>;
type ShareApi = Pick<LifeClient, "createLifeShare" | "getSharedLife" | "replaySharedLife">;
export type Api = Omit<LifeClient, keyof ShareApi>;
export type AccountSession = { signedIn: boolean; providers: Array<"google" | "discord" | "fake">; csrf?: string };
export type GameApi = Api & ShareApi & {
  session: () => Promise<AccountSession>;
  signIn: (provider: AccountSession["providers"][number]) => Promise<void>;
  signOut: () => Promise<void>;
};

/** A fresh device token: 64 hex characters from the browser's random source. */
function newDeviceToken(): string {
  const raw = crypto.getRandomValues(new Uint8Array(32));
  return Array.from(raw, (b) => b.toString(16).padStart(2, "0")).join("");
}

/**
 * Guest account: the device token lives in localStorage and is made on first use. The server keys the account
 * by it, so a reload (or a restart of the server) reaches the same Souls.
 */
export function createApi(baseUrl = "/"): GameApi {
  const endpoint = (path: string) => new URL(path, new URL(baseUrl, window.location.href));
  let account: AccountSession | undefined;
  let pendingSession: Promise<AccountSession> | undefined;
  const session = () => {
    pendingSession ??= (async () => {
      const response = await fetch(endpoint("/auth/session"), { credentials: "same-origin" });
      if (!response.ok) throw new Error("session unavailable");
      account = await response.json() as AccountSession;
      if (account.signedIn) localStorage.removeItem(TOKEN_KEY);
      return account;
    })().catch((error: unknown) => {
      pendingSession = undefined;
      throw error;
    });
    return pendingSession;
  };
  const withToken: Interceptor = (next) => async (req) => {
    if (req.method.name !== "GetSharedLife") {
      if (account?.csrf) {
        req.header.set("X-CSRF-Token", account.csrf);
      } else {
        const token = localStorage.getItem(TOKEN_KEY);
        if (token) req.header.set("Authorization", `Bearer ${token}`);
      }
    }
    return next(req);
  };
  const client = createClient(LifeService, createConnectTransport({ baseUrl, interceptors: [withToken] }));
  let pendingGuest: Promise<void> | undefined;
  const ensureAccount = async () => {
    if ((await session()).signedIn || localStorage.getItem(TOKEN_KEY)) return;
    pendingGuest ??= client.createGuestSoul({ deviceToken: newDeviceToken() }).then((guest) => {
      localStorage.setItem(TOKEN_KEY, guest.token);
    }).finally(() => {
      pendingGuest = undefined;
    });
    await pendingGuest;
  };
  const startLife: Api["startLife"] = async (req, opts) => {
    await ensureAccount();
    return client.startLife(req, opts);
  };
  const listSouls: Api["listSouls"] = async (req, opts) => {
    await ensureAccount();
    return client.listSouls(req, opts);
  };
  const getChronicle: Api["getChronicle"] = async (req, opts) => {
    await ensureAccount();
    return client.getChronicle(req, opts);
  };
  const replaySharedLife: ShareApi["replaySharedLife"] = async (req, opts) => {
    await ensureAccount();
    return client.replaySharedLife(req, opts);
  };
  const signIn: GameApi["signIn"] = async (provider) => {
    await ensureAccount();
    const response = await fetch(endpoint(`/auth/${provider}/start`), {
      method: "POST",
      credentials: "same-origin",
      headers: { Authorization: `Bearer ${localStorage.getItem(TOKEN_KEY) ?? ""}` },
    });
    if (!response.ok) throw new Error("sign-in unavailable");
    const { url } = await response.json() as { url: string };
    window.location.assign(url);
  };
  const signOut: GameApi["signOut"] = async () => {
    const current = await session();
    const response = await fetch(endpoint("/auth/sign-out"), {
      method: "POST",
      credentials: "same-origin",
      headers: { "X-CSRF-Token": current.csrf ?? "" },
    });
    if (!response.ok) throw new Error("sign-out unavailable");
    localStorage.removeItem(TOKEN_KEY);
    window.history.replaceState(null, "", "/");
    window.location.reload();
  };
  return { ...client, startLife, listSouls, getChronicle, replaySharedLife, session, signIn, signOut };
}
