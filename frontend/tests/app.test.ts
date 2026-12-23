import { beforeAll, beforeEach, expect, test, vi } from "vitest";
import { Api, ApiError, type FeedPost } from "../src/api";
import { startApp } from "../src/app";

const post = (n: number, extra: Partial<FeedPost> = {}): FeedPost => ({
  ID: `id-${n}`,
  UserID: "u",
  Title: `Post ${n}`,
  Content: `About ${n}`,
  CreatedAt: "2026-04-07T12:00:00Z",
  Username: "ada",
  ...extra,
});

const root = document.createElement("div");
const api = new Api();
const $ = <T extends HTMLElement>(selector: string) => root.querySelector<T>(selector)!;
const button = (text: string) => [...root.querySelectorAll("button")].find((b) => b.textContent === text)!;
const text = (expected: string) => vi.waitFor(() => expect(root.textContent).toContain(expected));

async function go(hash: string) {
  if (location.hash === hash) {
    window.dispatchEvent(new Event("hashchange"));
    return;
  }
  const changed = new Promise((resolve) => window.addEventListener("hashchange", resolve, { once: true }));
  location.hash = hash;
  await changed;
}

function submit(values: Record<string, string>) {
  for (const [name, value] of Object.entries(values)) $<HTMLInputElement>(`[name=${name}]`).value = value;
  $("form").dispatchEvent(new Event("submit", { cancelable: true }));
}

beforeAll(() => {
  document.body.append(root);
  HTMLMediaElement.prototype.load = () => {}; // jsdom has no media support
  startApp(root, api);
});

beforeEach(() => {
  vi.restoreAllMocks();
  sessionStorage.setItem("agora.token", "t");
});

test("signing in leads to the feed", async () => {
  sessionStorage.clear();
  await go("#/feed");
  await text("A video feed that ends");
  vi.spyOn(api, "login").mockImplementation(async () => sessionStorage.setItem("agora.token", "t"));
  vi.spyOn(api, "feed").mockResolvedValue([post(1), post(2)]);
  submit({ username: "ada", password: "password123" });
  await text("2 videos, then you're done");
  expect(api.login).toHaveBeenCalledWith("ada", "password123");
});

test("wrong credentials are explained", async () => {
  sessionStorage.clear();
  await go("#/feed");
  await text("Sign in");
  vi.spyOn(api, "login").mockRejectedValue(new ApiError(401, "Password is incorrect."));
  submit({ username: "ada", password: "wrongpassword" });
  await text("That username and password don't match.");
  expect(button("Sign in").disabled).toBe(false);
});

test("the feed loads no video until asked, then marks it as played", async () => {
  vi.spyOn(api, "feed").mockResolvedValue([post(1), post(2)]);
  const video = vi.spyOn(api, "videoUrl").mockResolvedValue("/api/video-1");
  await go("#/feed");
  await text("That's the end");
  expect(video).not.toHaveBeenCalled();
  expect($("video")).toBeNull();
  expect(root.textContent).toContain("0 of 2 played");

  button("Play video").click();
  await vi.waitFor(() => expect($("video")).not.toBeNull());
  expect(video).toHaveBeenCalledExactlyOnceWith("id-1");
  expect($("video").getAttribute("src")).toBe("/api/video-1");
  $("video").dispatchEvent(new Event("loadedmetadata"));
  await text("1 of 2 played");
});

test("a failed video can be retried", async () => {
  vi.spyOn(api, "feed").mockResolvedValue([post(1)]);
  vi.spyOn(api, "videoUrl").mockRejectedValue(new ApiError(404, "missing file"));
  await go("#/feed");
  await text("That's the end");
  button("Play video").click();
  await text("missing file");
  expect(button("Play video").disabled).toBe(false);
});

test("a video that breaks off resumes with a new URL", async () => {
  vi.spyOn(api, "feed").mockResolvedValue([post(1)]);
  vi.spyOn(api, "videoUrl").mockResolvedValueOnce("/api/old").mockResolvedValueOnce("/api/new");
  await go("#/feed");
  await text("That's the end");
  button("Play video").click();
  await vi.waitFor(() => expect($("video")).not.toBeNull());
  const first = $<HTMLVideoElement>("video");
  first.dispatchEvent(new Event("loadedmetadata"));
  first.currentTime = 42;
  first.dispatchEvent(new Event("error"));
  await text("The video stopped loading.");

  button("Play video").click();
  await vi.waitFor(() => expect($("video")?.getAttribute("src")).toBe("/api/new"));
  $("video").dispatchEvent(new Event("loadedmetadata"));
  expect($<HTMLVideoElement>("video").currentTime).toBe(42);
});

test("a video that never starts can be retried", async () => {
  vi.spyOn(api, "feed").mockResolvedValue([post(1)]);
  vi.spyOn(api, "videoUrl").mockResolvedValue("/api/broken");
  await go("#/feed");
  await text("That's the end");
  button("Play video").click();
  await vi.waitFor(() => expect($("video")).not.toBeNull());
  $("video").dispatchEvent(new Event("error"));
  await text("This video can't be played.");
  expect(button("Play video").disabled).toBe(false);
  expect(root.textContent).toContain("0 of 1 played");
});

test("leaving the page stops the download", async () => {
  vi.spyOn(api, "feed").mockResolvedValue([post(1)]);
  vi.spyOn(api, "videoUrl").mockResolvedValue("/api/video-1");
  await go("#/feed");
  await text("That's the end");
  button("Play video").click();
  await vi.waitFor(() => expect($("video")).not.toBeNull());
  const video = $("video");
  await go("#/post");
  expect(video.hasAttribute("src")).toBe(false);
});

test("post content is never parsed as HTML", async () => {
  const attack = "<img src=x onerror=alert(1)>";
  vi.spyOn(api, "feed").mockResolvedValue([post(1, { Title: attack, Content: attack, Username: attack })]);
  await go("#/feed");
  await text(attack);
  expect($("img")).toBeNull();
});

test("an empty feed invites the first post", async () => {
  vi.spyOn(api, "feed").mockResolvedValue([]);
  await go("#/feed");
  await text("Nothing posted yet");
});

test("a load error can be retried", async () => {
  const feed = vi.spyOn(api, "feed").mockRejectedValueOnce(new ApiError(500, "could not load feed"));
  await go("#/feed");
  await text("could not load feed");
  feed.mockResolvedValue([post(1)]);
  button("Try again").click();
  await text("One video, then you're done");
});

test("a slow page does not replace the one opened after it", async () => {
  let finish!: (posts: FeedPost[]) => void;
  vi.spyOn(api, "feed").mockReturnValue(new Promise((resolve) => (finish = resolve)));
  await go("#/feed");
  await go("#/post");
  await text("MP4, up to 200 MB");
  finish([post(1)]);
  await new Promise((resolve) => setTimeout(resolve));
  expect(root.textContent).not.toContain("That's the end");
});

test("deleting a post asks first", async () => {
  vi.spyOn(api, "myPosts").mockResolvedValue([post(1)]);
  const remove = vi.spyOn(api, "deletePost").mockResolvedValue();
  const confirm = vi.spyOn(window, "confirm").mockReturnValue(false);
  await go("#/yours");
  await text("Post 1");
  button("Delete").click();
  expect(remove).not.toHaveBeenCalled();

  confirm.mockReturnValue(true);
  button("Delete").click();
  await vi.waitFor(() => expect(remove).toHaveBeenCalledWith("id-1"));
});

test("editing a post saves and shows the new text", async () => {
  vi.spyOn(api, "myPosts").mockResolvedValue([post(1)]);
  vi.spyOn(api, "updatePost").mockImplementation(async (_id, Title, Content) => post(1, { Title, Content }));
  await go("#/yours");
  await text("Post 1");
  button("Edit").click();
  submit({ title: "Renamed", content: "New text" });
  await text("Renamed");
  expect(api.updatePost).toHaveBeenCalledWith("id-1", "Renamed", "New text");
});

test.each([
  [409, "That username or email is already taken."],
  [429, "Too many attempts."],
])("a %i on sign-up is explained", async (status, expected) => {
  sessionStorage.clear();
  await go("#/feed");
  await text("Sign in");
  button("New here? Create an account").click();
  vi.spyOn(api, "register").mockRejectedValue(new ApiError(status, "raw"));
  submit({ username: "ada", email: "ada@example.com", password: "password123" });
  await text(expected);
});

test.each([
  [413, "That video is over 200 MB."],
  [415, "That file isn't an MP4 video."],
])("a %i on upload is explained", async (status, expected) => {
  await go("#/post");
  await text("Post a video");
  vi.spyOn(api, "createPost").mockRejectedValue(new ApiError(status, "raw"));
  submit({ title: "Clip" });
  await text(expected);
});

test("a taken username on the profile is explained", async () => {
  vi.spyOn(api, "profile").mockResolvedValue({ Username: "ada", Email: "ada@example.com" });
  await go("#/account");
  await text("Profile");
  vi.spyOn(api, "updateProfile").mockRejectedValue(new ApiError(409, "raw"));
  submit({ username: "bob" });
  await text("That username or email is already taken.");
});

test("the upload form uses the field names the API expects", async () => {
  await go("#/post");
  await text("Post a video");
  const names = [...root.querySelectorAll<HTMLInputElement>("[name]")].map((input) => input.name);
  expect(names).toEqual(["file", "title", "content"]);
});
