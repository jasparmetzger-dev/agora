import { beforeEach, expect, test, vi } from "vitest";
import { Api, ApiError } from "../src/api";

const respond = (status: number, body: unknown) =>
  vi.fn(async (_url: string, _init: RequestInit) => new Response(JSON.stringify(body), { status }));

let api: Api;
beforeEach(() => {
  sessionStorage.clear();
  api = new Api();
});

async function signIn() {
  vi.stubGlobal("fetch", respond(200, { token: "t0k" }));
  await api.login("ada", "password123");
}

test("login stores the token and later requests send it", async () => {
  expect(api.signedIn).toBe(false);
  await signIn();
  expect(api.signedIn).toBe(true);

  const fetch = respond(200, { posts: [] });
  vi.stubGlobal("fetch", fetch);
  await api.feed();
  expect(fetch.mock.calls[0][0]).toBe("/api/feed");
  expect(fetch.mock.calls[0][1].headers).toMatchObject({ Authorization: "Bearer t0k" });
});

test("failed login surfaces the status and does not count as an expired session", async () => {
  vi.stubGlobal("fetch", respond(401, { error: "Password is incorrect." }));
  api.onSessionExpired = vi.fn();
  await expect(api.login("ada", "wrongpassword")).rejects.toMatchObject({ status: 401 });
  expect(api.onSessionExpired).not.toHaveBeenCalled();
});

test("a rejected token ends the session", async () => {
  await signIn();
  api.onSessionExpired = vi.fn();
  vi.stubGlobal("fetch", respond(401, { error: "invalid or expired token" }));
  await expect(api.feed()).rejects.toBeInstanceOf(ApiError);
  expect(api.signedIn).toBe(false);
  expect(api.onSessionExpired).toHaveBeenCalledOnce();
});

test("a wrong current password keeps the session", async () => {
  await signIn();
  vi.stubGlobal("fetch", respond(401, { error: "invalid old_password" }));
  await expect(api.changePassword("wrong", "newpassword123")).rejects.toMatchObject({ status: 401 });
  expect(api.signedIn).toBe(true);
});

test("changing the password switches to the new token", async () => {
  await signIn();
  vi.stubGlobal("fetch", respond(200, { token: "fresh" }));
  await api.changePassword("password123", "newpassword123");

  const fetch = respond(200, { posts: [] });
  vi.stubGlobal("fetch", fetch);
  await api.feed();
  expect(fetch.mock.calls[0][1].headers).toMatchObject({ Authorization: "Bearer fresh" });
});

test("form data is sent without a JSON content type", async () => {
  const fetch = respond(200, {});
  vi.stubGlobal("fetch", fetch);
  const data = new FormData();
  await api.createPost(data);
  expect(fetch.mock.calls[0][1].body).toBe(data);
  expect(fetch.mock.calls[0][1].headers).not.toHaveProperty("Content-Type");
});

test("video URLs go through the API prefix", async () => {
  await signIn();
  const fetch = respond(200, { url: "/posts/p1/video?expires=1&signature=ab" });
  vi.stubGlobal("fetch", fetch);
  expect(await api.videoUrl("p1")).toBe("/api/posts/p1/video?expires=1&signature=ab");
  expect(fetch.mock.calls[0][0]).toBe("/api/posts/p1/video/url");
});

test("network failure gives a readable message", async () => {
  vi.stubGlobal("fetch", vi.fn().mockRejectedValue(new TypeError("Failed to fetch")));
  await expect(api.feed()).rejects.toThrow("Can't reach Agora");
});
