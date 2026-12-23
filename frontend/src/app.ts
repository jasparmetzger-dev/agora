import type { Api } from "./api";
import { el, message } from "./dom";
import { accountView, authView, feedView, postView, yoursView, type View } from "./views";

const ROUTES: Record<string, { label: string; view: View }> = {
  "#/feed": { label: "Feed", view: feedView },
  "#/yours": { label: "Your posts", view: yoursView },
  "#/account": { label: "Account", view: accountView },
  "#/post": { label: "Post a video", view: postView },
};

export function startApp(root: HTMLElement, api: Api): void {
  let cleanup: (() => void)[] = [];
  let current = 0;

  async function render(notice = ""): Promise<void> {
    const run = ++current;
    cleanup.forEach((fn) => fn());
    const jobs: (() => void)[] = (cleanup = []);

    const main = el("main");
    const context = { api, onLeave: (fn: () => void) => void jobs.push(fn), refresh: () => void render() };

    if (!api.signedIn) {
      root.replaceChildren(main);
      main.append(await authView(context));
      if (notice) main.prepend(el("p", { className: "notice", role: "alert" }, notice));
      return;
    }

    const path = location.hash in ROUTES ? location.hash : "#/feed";
    const nav = el("nav");
    nav.setAttribute("aria-label", "Main");
    for (const [href, { label }] of Object.entries(ROUTES)) {
      const link = el("a", { href }, label);
      if (href === path) link.setAttribute("aria-current", "page");
      nav.append(link);
    }
    root.replaceChildren(el("header", {}, el("a", { href: "#/feed", className: "wordmark" }, "Agora"), nav), main);
    main.append(el("p", { className: "loading" }, "Loading…"));

    let content: Node;
    try {
      content = await ROUTES[path].view(context);
    } catch (error) {
      content = el(
        "div",
        { className: "notice" },
        el("p", {}, message(error)),
        el("button", { onclick: () => void render() }, "Try again"),
      );
    }
    // A slow response must not replace a page the user has since moved on to.
    if (run === current) main.replaceChildren(content);
  }

  api.onSessionExpired = () => void render("Your session has expired. Sign in again.");
  window.addEventListener("hashchange", () => void render());
  void render();
}
