import { Code } from "@connectrpc/connect";
import { afterEach, expect, test, vi } from "vitest";
import { createApi, playerError } from "./api";
import { vi as text } from "./i18n";

const origin = "http://localhost:5197";
const tokenKey = "cestlavie.token";

afterEach(() => {
  vi.unstubAllGlobals();
  localStorage.clear();
});

test("the first write recovers when another tab signs in during guest provisioning", async () => {
  let signedIn = false;
  vi.stubGlobal("fetch", async (input: URL | string, options?: RequestInit) => {
    const path = new URL(input).pathname.split("/").at(-1)!;
    if (path === "session") return Response.json({ signedIn, providers: [], csrf: signedIn ? "new-proof" : undefined });
    if (path === "CreateGuestSoul") {
      expect(signedIn).toBe(false);
      signedIn = true;
      return Response.json({ code: "permission_denied", message: "invalid CSRF proof" }, { status: 403 });
    }
    expect(path).toBe("StartLife");
    expect(new Headers(options?.headers).get("X-CSRF-Token")).toBe("new-proof");
    return Response.json({ life: { lifeId: "signed-in-life" } });
  });
  const session = vi.fn();
  const api = createApi(origin, session);
  await expect(api.startLife({})).resolves.toMatchObject({ life: { lifeId: "signed-in-life" } });
  expect(session).toHaveBeenLastCalledWith(expect.objectContaining({ signedIn: true }), true);
  expect(localStorage.getItem(tokenKey)).toBeNull();
});

test("a delayed signed-in lookup preserves the guest created after sign-out", async () => {
  let signedIn = true;
  let finishLookup!: () => void;
  vi.stubGlobal("fetch", async (input: URL | string, options?: RequestInit) => {
    const path = new URL(input).pathname.split("/").at(-1);
    if (path === "session") {
      if (signedIn) return new Promise<Response>((resolve) => {
        finishLookup = () => resolve(Response.json({ signedIn: true, csrf: "old-proof", providers: [] }));
      });
      return Response.json({ signedIn: false, providers: [] });
    }
    if (path === "CreateGuestSoul") return Response.json({ token: "new-guest" });
    expect(path).toBe("StartLife");
    expect(new Headers(options?.headers).get("Authorization")).toBe("Bearer new-guest");
    return Response.json({ life: { lifeId: "guest-life" } });
  });

  const firstTab = createApi(origin);
  const secondTab = createApi(origin);
  const lookup = firstTab.refreshSession();
  signedIn = false;
  await secondTab.startLife({});
  finishLookup();
  const session = await lookup;
  expect(localStorage.getItem(tokenKey)).toBe("new-guest");
  expect(session.signedIn).toBe(false);
  await expect(secondTab.startLife({})).resolves.toMatchObject({ life: { lifeId: "guest-life" } });
});

test("guest provisioning refreshes the session after both attempts are rejected", async () => {
  const signedIn = { signedIn: true, providers: [], csrf: "latest-proof" };
  let attempts = 0;
  vi.stubGlobal("fetch", async (input: URL | string, options?: RequestInit) => {
    const path = new URL(input).pathname.split("/").at(-1);
    if (path === "session") {
      return Response.json(attempts === 2 ? signedIn : { signedIn: false, providers: [] });
    }
    if (path === "CreateGuestSoul") {
      attempts++;
      return Response.json({ code: "permission_denied" }, { status: 403 });
    }
    expect(path).toBe("StartLife");
    expect(new Headers(options?.headers).get("X-CSRF-Token")).toBe(signedIn.csrf);
    return Response.json({ life: { lifeId: "signed-in-life" } });
  });

  const onSession = vi.fn();
  const api = createApi(origin, onSession);
  await expect(api.startLife({})).resolves.toMatchObject({ life: { lifeId: "signed-in-life" } });
  expect(attempts).toBe(2);
  expect(onSession).toHaveBeenLastCalledWith(signedIn, true);
});

test("a rejected write refreshes the session even with an older lookup in flight", async () => {
  localStorage.setItem(tokenKey, "old-guest");
  const guest = { signedIn: false, providers: [] };
  const signedIn = { signedIn: true, providers: [], csrf: "new-proof" };
  let nextSession = guest;
  let olderLookup: Promise<unknown> | undefined;
  let finishLookup!: () => void;
  let delayNextLookup = false;
  const api = createApi(origin);
  vi.stubGlobal("fetch", async (input: URL | string, options?: RequestInit) => {
    const path = new URL(input).pathname.split("/").at(-1);
    if (path === "session") {
      if (delayNextLookup) {
        delayNextLookup = false;
        return new Promise<Response>((resolve) => {
          finishLookup = () => resolve(Response.json(guest));
        });
      }
      return Response.json(nextSession);
    }
    expect(path).toBe("StartLife");
    if (!nextSession.signedIn) {
      delayNextLookup = true;
      olderLookup = api.refreshSession();
      nextSession = signedIn;
      return Response.json({ code: "permission_denied" }, { status: 403 });
    }
    expect(new Headers(options?.headers).get("X-CSRF-Token")).toBe("new-proof");
    return Response.json({ life: { lifeId: "retried-life" } });
  });

  // Observe the newer write before delivering the stale lookup's reply.
  const result = api.startLife({});
  let timeout: ReturnType<typeof setTimeout> | undefined;
  try {
    const waitingForOldLookup = new Promise<never>((_, reject) => {
      timeout = setTimeout(() => reject(new Error("retry is waiting for the stale lookup")), 500);
    });
    await expect(Promise.race([result, waitingForOldLookup])).resolves.toMatchObject({ life: { lifeId: "retried-life" } });
  } finally {
    clearTimeout(timeout);
    finishLookup?.();
  }
  await expect(olderLookup).resolves.toMatchObject(signedIn);
  await expect(api.session()).resolves.toMatchObject(signedIn);
});

test("a write that is rejected again refreshes the session before reporting failure", async () => {
  localStorage.setItem(tokenKey, "old-guest");
  const signedOut = { signedIn: false, providers: [] };
  const signedIn = { signedIn: true, providers: [], csrf: "new-proof" };
  let current = signedOut;
  let writes = 0;
  vi.stubGlobal("fetch", async (input: URL | string, options?: RequestInit) => {
    const path = new URL(input).pathname.split("/").at(-1);
    if (path === "session") return Response.json(current);
    expect(path).toBe("StartLife");
    writes++;
    const headers = new Headers(options?.headers);
    if (writes === 1) {
      expect(headers.get("Authorization")).toBe("Bearer old-guest");
      current = signedIn;
      return Response.json({ code: "permission_denied" }, { status: 403 });
    }
    expect(headers.get("X-CSRF-Token")).toBe(signedIn.csrf);
    current = signedOut;
    return Response.json({ code: "unauthenticated" }, { status: 401 });
  });

  const onSession = vi.fn();
  const api = createApi(origin, onSession);
  await expect(api.startLife({})).rejects.toMatchObject({ code: Code.Unauthenticated });
  expect(writes).toBe(2);
  expect(onSession).toHaveBeenLastCalledWith(signedOut, true);
  await expect(api.session()).resolves.toEqual(signedOut);
});

test("a failed request names its cause instead of the account", async () => {
  let sessionCalls = 0;
  let serverUp = true;
  vi.stubGlobal("fetch", async (input: URL | string) => {
    const path = new URL(input).pathname.split("/").at(-1);
    if (path === "session") {
      sessionCalls++;
      // The server restarts during a deploy: the first lookup meets Cloudflare's 502 and is retried.
      return sessionCalls === 1 ? new Response("<html>Bad gateway</html>", { status: 502 }) : Response.json({ signedIn: false, providers: [] });
    }
    if (path === "CreateGuestSoul") return Response.json({ token: "guest" });
    if (!serverUp) throw new TypeError("Failed to fetch");
    return Response.json({ code: "internal", message: "boom" }, { status: 500 });
  });
  const api = createApi(origin);
  const failure = await api.startLife({}).catch((error: Error) => error);
  expect(sessionCalls).toBe(2);
  expect(playerError(failure as Error, "fallback")).toBe(text.failure.server);
  serverUp = false;
  const lost = await api.startLife({}).catch((error: Error) => error);
  expect(playerError(lost as Error, "fallback")).toBe(text.failure.network);
});
