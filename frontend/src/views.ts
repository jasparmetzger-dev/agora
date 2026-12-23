import { ApiError, type Api, type FeedPost, type Post } from "./api";
import { colonnade, paintedColumns } from "./colonnade";
import { el, field, form, formatDate, message, textField } from "./dom";

export interface Context {
  api: Api;
  /** Registers work to do when the user leaves the view. */
  onLeave: (fn: () => void) => void;
  refresh: () => void;
}

export type View = (context: Context) => Promise<Node>;

const PASSWORD = { type: "password", minLength: 8 };

function accountError(error: unknown): string {
  return error instanceof ApiError && error.status === 409
    ? "That username or email is already taken. Try another."
    : message(error);
}

function uploadError(error: unknown): string {
  if (error instanceof ApiError && error.status === 413) return "That video is over 200 MB. Choose a smaller one.";
  if (error instanceof ApiError && error.status === 415) return "That file isn't an MP4 video. Choose another.";
  return message(error);
}

export const authView: View = async ({ api, refresh }) => {
  const panel = el("div", { className: "panel" });

  const show = (mode: "login" | "register") => {
    const login = mode === "login";
    const fields = [field("Username", { name: "username", autocomplete: "username", maxLength: 255 })];
    if (!login) fields.push(field("Email", { name: "email", type: "email", autocomplete: "email" }));
    fields.push(
      field(
        "Password",
        { ...PASSWORD, name: "password", autocomplete: login ? "current-password" : "new-password" },
        login ? undefined : "At least 8 characters",
      ),
    );
    panel.replaceChildren(
      el("h2", {}, login ? "Sign in" : "Create an account"),
      form(
        {
          submit: login ? "Sign in" : "Create account",
          busy: login ? "Signing in…" : "Creating account…",
          onSubmit: async (data) => {
            const get = (name: string) => String(data.get(name));
            if (login) await api.login(get("username"), get("password"));
            else await api.register(get("username"), get("email"), get("password"));
            refresh();
          },
          explain: (error) =>
            login && error instanceof ApiError && error.status === 401
              ? "That username and password don't match."
              : accountError(error),
        },
        ...fields,
      ),
      el(
        "button",
        { type: "button", className: "quiet", onclick: () => show(login ? "register" : "login") },
        login ? "New here? Create an account" : "Have an account? Sign in",
      ),
    );
  };
  show("login");

  return el(
    "div",
    { className: "welcome" },
    el(
      "div",
      {},
      el("p", { className: "wordmark" }, "Agora"),
      el("h1", {}, "A video feed that ends"),
      el(
        "p",
        { className: "lead" },
        "See the newest posts in order. Nothing plays until you press play, and nothing more loads when you reach the end.",
      ),
      paintedColumns(6),
    ),
    panel,
  );
};

export const feedView: View = async ({ api, onLeave }) => {
  const posts = await api.feed();
  if (posts.length === 0) {
    return el(
      "div",
      { className: "empty" },
      el("h1", {}, "Nothing posted yet"),
      el("p", {}, "The first video here could be yours."),
      el("a", { href: "#/post", className: "button" }, "Post a video"),
    );
  }

  const articles = posts.map((post, i) => feedPost(post, player(api, post, onLeave, () => columns.fill(i))));
  const columns = colonnade(posts.map((post) => post.Title), (i) => {
    articles[i].scrollIntoView({ block: "start" });
    articles[i].focus({ preventScroll: true });
  });
  return el(
    "div",
    { className: "feed" },
    el("h1", {}, posts.length === 1 ? "One video, then you're done" : `${posts.length} videos, then you're done`),
    columns.node,
    ...articles,
    el(
      "footer",
      {},
      el("h2", {}, "That's the end"),
      el("p", {}, "Nothing more will load. Come back whenever you like."),
    ),
  );
};

function feedPost(post: FeedPost, video: Node): HTMLElement {
  return el(
    "article",
    { tabIndex: -1 },
    video,
    el(
      "div",
      {},
      el("h2", {}, post.Title || "Untitled"),
      el("p", { className: "byline" }, `${post.Username}, ${formatDate(post.CreatedAt)}`),
      el("p", { className: "content" }, post.Content),
    ),
  );
}

/** Loads nothing until a click, then streams. If the stream breaks, pressing play gets a new URL and resumes. */
function player(api: Api, post: Post, onLeave: Context["onLeave"], onPlay: () => void): HTMLElement {
  const button = el("button", { className: "play" }, "Play video");
  button.setAttribute("aria-label", `Play ${post.Title || "untitled video"}`);
  const status = el("p", { className: "status error" });
  status.setAttribute("role", "status");
  const frame = el("div", { className: "player" }, button, status);
  let left = false;
  let resumeAt = 0;
  let stop = () => {};
  onLeave(() => {
    left = true;
    stop();
  });

  const offerPlay = (reason: string) => {
    button.disabled = false;
    button.textContent = "Play video";
    status.textContent = reason;
    frame.replaceChildren(button, status);
  };

  button.addEventListener("click", async () => {
    button.disabled = true;
    button.textContent = "Loading video…";
    status.textContent = "";
    try {
      const src = await api.videoUrl(post.ID);
      if (left) return;
      const video = el("video", { src, controls: true, autoplay: true, playsInline: true });
      let loaded = false;
      video.addEventListener("loadedmetadata", () => {
        loaded = true;
        if (resumeAt > 0) video.currentTime = resumeAt;
        onPlay();
      });
      video.addEventListener("error", () => {
        if (loaded) resumeAt = video.currentTime;
        offerPlay(
          loaded
            ? "The video stopped loading. Press play to continue."
            : "This video can't be played. Try again, or try another browser.",
        );
        button.focus();
      });
      // Removing the element alone would let it keep downloading.
      stop = () => {
        video.removeAttribute("src");
        video.load();
      };
      frame.replaceChildren(video);
      video.focus();
    } catch (error) {
      offerPlay(message(error));
    }
  });
  return frame;
}

export const postView: View = async ({ api }) =>
  el(
    "div",
    { className: "narrow" },
    el("h1", {}, "Post a video"),
    form(
      {
        submit: "Post video",
        busy: "Uploading…",
        onSubmit: async (data) => {
          await api.createPost(data);
          location.hash = "#/yours";
        },
        explain: uploadError,
      },
      field("Video", { name: "file", type: "file", accept: "video/mp4" }, "MP4, up to 200 MB"),
      field("Title", { name: "title", maxLength: 255 }),
      textField("Description", "content"),
    ),
  );

export const yoursView: View = async ({ api, onLeave, refresh }) => {
  const posts = await api.myPosts();
  if (posts.length === 0) {
    return el(
      "div",
      { className: "empty" },
      el("h1", {}, "You haven't posted yet"),
      el("a", { href: "#/post", className: "button" }, "Post a video"),
    );
  }
  return el(
    "div",
    { className: "feed" },
    el("h1", {}, "Your posts"),
    ...posts.map((post) => ownPost(api, post, onLeave, refresh)),
  );
};

function ownPost(api: Api, post: Post, onLeave: Context["onLeave"], refresh: () => void): HTMLElement {
  const details = el("div");
  const status = el("p", { className: "status error" });
  status.setAttribute("role", "status");

  const remove = async () => {
    if (!confirm(`Delete "${post.Title}"? This can't be undone.`)) return;
    try {
      await api.deletePost(post.ID);
      refresh();
    } catch (error) {
      status.textContent = message(error);
    }
  };

  const read = () =>
    details.replaceChildren(
      el("h2", {}, post.Title || "Untitled"),
      el("p", { className: "byline" }, formatDate(post.CreatedAt)),
      el("p", { className: "content" }, post.Content),
      el(
        "div",
        { className: "actions" },
        el("button", { onclick: edit }, "Edit"),
        el("button", { className: "danger", onclick: () => void remove() }, "Delete"),
      ),
      status,
    );

  const edit = () => {
    details.replaceChildren(
      form(
        {
          submit: "Save changes",
          busy: "Saving…",
          onSubmit: async (data) => {
            post = await api.updatePost(post.ID, String(data.get("title")), String(data.get("content")));
            read();
          },
        },
        field("Title", { name: "title", value: post.Title, maxLength: 255 }),
        textField("Description", "content", post.Content),
      ),
      el("button", { className: "quiet", onclick: read }, "Cancel"),
    );
    details.querySelector("input")?.focus();
  };

  read();
  return el("article", {}, player(api, post, onLeave, () => {}), details);
}

export const accountView: View = async ({ api, refresh }) => {
  const user = await api.profile();
  return el(
    "div",
    { className: "narrow" },
    el("h1", {}, "Account"),
    el(
      "section",
      {},
      el("h2", {}, "Profile"),
      form(
        {
          submit: "Save changes",
          busy: "Saving…",
          onSubmit: async (data) => {
            await api.updateProfile(String(data.get("username")), String(data.get("email")));
            return "Changes saved.";
          },
          explain: accountError,
        },
        field("Username", { name: "username", value: user.Username, maxLength: 255 }),
        field("Email", { name: "email", type: "email", value: user.Email }),
      ),
    ),
    el(
      "section",
      {},
      el("h2", {}, "Password"),
      form(
        {
          submit: "Change password",
          busy: "Changing password…",
          onSubmit: async (data, node) => {
            await api.changePassword(String(data.get("old")), String(data.get("new")));
            node.reset();
            return "Password changed. Your other devices are signed out.";
          },
          explain: (error) =>
            error instanceof ApiError && error.status === 401
              ? "Your current password isn't right."
              : message(error),
        },
        field("Current password", { type: "password", name: "old", autocomplete: "current-password" }),
        field("New password", { ...PASSWORD, name: "new", autocomplete: "new-password" }, "At least 8 characters"),
      ),
    ),
    el(
      "button",
      {
        onclick: () => {
          api.signOut();
          refresh();
        },
      },
      "Sign out",
    ),
  );
};
