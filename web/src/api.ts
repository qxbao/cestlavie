import { createClient, type Client, type Interceptor } from "@connectrpc/connect";
import { createConnectTransport } from "@connectrpc/connect-web";
import { LifeService } from "./gen/cestlavie/v1/life_pb";

const TOKEN_KEY = "cestlavie.token";

/** The API contract the UI uses; tests substitute a fake. */
export type Api = Client<typeof LifeService>;

/** Guest Soul: the device token lives in localStorage and is created on first use. */
export function createApi(baseUrl = "/"): Api {
  const withToken: Interceptor = (next) => async (req) => {
    const token = localStorage.getItem(TOKEN_KEY);
    if (token) req.header.set("Authorization", `Bearer ${token}`);
    return next(req);
  };
  const client = createClient(LifeService, createConnectTransport({ baseUrl, interceptors: [withToken] }));
  const startLife: Api["startLife"] = async (req, opts) => {
    if (!localStorage.getItem(TOKEN_KEY)) {
      const soul = await client.createGuestSoul({});
      localStorage.setItem(TOKEN_KEY, soul.token);
    }
    return client.startLife(req, opts);
  };
  return { ...client, startLife };
}
