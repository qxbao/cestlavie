import { createClient, type Client, type Interceptor } from "@connectrpc/connect";
import { createConnectTransport } from "@connectrpc/connect-web";
import { LifeService } from "./gen/cestlavie/v1/life_pb";

const TOKEN_KEY = "cestlavie.token";

/** The API contract the UI uses; tests substitute a fake. */
export type Api = Client<typeof LifeService>;

/** A fresh device token: 64 hex characters from the browser's random source. */
function newDeviceToken(): string {
  const raw = crypto.getRandomValues(new Uint8Array(32));
  return Array.from(raw, (b) => b.toString(16).padStart(2, "0")).join("");
}

/**
 * Guest account: the device token lives in localStorage and is made on first use. The server keys the account
 * by it, so a reload (or a restart of the server) reaches the same Souls.
 */
export function createApi(baseUrl = "/"): Api {
  const withToken: Interceptor = (next) => async (req) => {
    const token = localStorage.getItem(TOKEN_KEY);
    if (token) req.header.set("Authorization", `Bearer ${token}`);
    return next(req);
  };
  const client = createClient(LifeService, createConnectTransport({ baseUrl, interceptors: [withToken] }));
  const ensureAccount = async () => {
    if (localStorage.getItem(TOKEN_KEY)) return;
    const soul = await client.createGuestSoul({ deviceToken: newDeviceToken() });
    localStorage.setItem(TOKEN_KEY, soul.token);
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
  return { ...client, startLife, listSouls, getChronicle };
}
