// Loại đầu vào: đăng nhập lại giữa hai lần cấp tài khoản khách với lỗi 403, đăng nhập lại giữa hai lần cấp tài khoản khách với lỗi 401

import { afterEach, expect, test, vi } from "vitest";
import { createApi } from "./api";

afterEach(() => {
  vi.unstubAllGlobals();
  localStorage.clear();
});

test.each([
  { status: 403, code: "permission_denied" },
  { status: 401, code: "unauthenticated" },
])("cross-tab sign-in during guest provisioning ($status)", async ({ status, code }) => {
  const guest = { signedIn: false, providers: [] };
  const signedIn = { signedIn: true, providers: [], csrf: "replacement-session-proof" };
  let current: typeof guest | typeof signedIn = guest;
  let provisions = 0;
  let signedOutBetweenAttempts = false;
  vi.stubGlobal("fetch", async (input: URL | string, options?: RequestInit) => {
    const path = new URL(input).pathname.split("/").at(-1);
    if (path === "session") {
      if (provisions === 1 && !signedOutBetweenAttempts) {
        signedOutBetweenAttempts = true;
        // The lookup captures the signed-out state just before the next sign-in.
        current = guest;
        const response = Response.json(current);
        current = signedIn;
        return response;
      }
      return Response.json(current);
    }
    if (path === "CreateGuestSoul") {
      // Another tab signs in before the first provisioning request, then signs out
      // before the session lookup, and signs back in before the next guest request.
      if (++provisions === 1) {
        current = signedIn;
        return Response.json({ code: "permission_denied" }, { status: 403 });
      }
      expect(current).toEqual(signedIn);
      return Response.json({ code }, { status });
    }
    expect(path).toBe("StartLife");
    const headers = new Headers(options?.headers);
    expect(headers.get("X-CSRF-Token")).toBe(signedIn.csrf);
    expect(headers.get("Authorization")).toBeNull();
    return Response.json({ life: { lifeId: "a521d69e-a682-4434-9f62-f4c7e7dcf33d" } });
  });

  const onSession = vi.fn();
  const api = createApi("http://localhost:5197", onSession);
  const result = await Promise.allSettled([api.startLife({ name: "An Bình" })]);
  expect(provisions).toBeGreaterThan(0);
  expect(onSession.mock.calls.at(-1)?.[0], JSON.stringify(result)).toMatchObject(signedIn);
  await expect(api.startLife({ name: "Minh An" })).resolves.toMatchObject({
    life: { lifeId: "a521d69e-a682-4434-9f62-f4c7e7dcf33d" },
  });
});
