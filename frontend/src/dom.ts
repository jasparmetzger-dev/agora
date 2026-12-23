import { ApiError } from "./api";

type Child = Node | string;

/** Creates an element. Strings become text nodes, so user content is never parsed as HTML. */
export function el<K extends keyof HTMLElementTagNameMap>(
  tag: K,
  props: Partial<HTMLElementTagNameMap[K]> = {},
  ...children: Child[]
): HTMLElementTagNameMap[K] {
  const node = Object.assign(document.createElement(tag), props);
  node.append(...children);
  return node;
}

export function field(label: string, props: Partial<HTMLInputElement>, hint?: string): HTMLElement {
  const input = el("input", { required: true, ...props });
  const wrapper = el("label", { className: "field" }, el("span", {}, label), input);
  if (hint) wrapper.append(el("small", {}, hint));
  return wrapper;
}

export function textField(label: string, name: string, value = ""): HTMLElement {
  return el("label", { className: "field" }, el("span", {}, label), el("textarea", { name, value, rows: 4 }));
}

export interface FormOptions {
  submit: string;
  busy: string;
  onSubmit: (data: FormData, form: HTMLFormElement) => Promise<string | void>;
  /** Turns an error into text for the user. */
  explain?: (error: unknown) => string;
}

export function message(error: unknown): string {
  if (error instanceof ApiError && error.status === 429) return "Too many attempts. Wait a minute and try again.";
  return error instanceof Error ? error.message : String(error);
}

/** A form that blocks double submits and reports its result next to the button. */
export function form(options: FormOptions, ...fields: Child[]): HTMLFormElement {
  const button = el("button", { type: "submit", className: "primary" }, options.submit);
  const status = el("p", { className: "status" });
  status.setAttribute("role", "status");
  const node = el("form", {}, ...fields, el("div", { className: "actions" }, button), status);
  node.addEventListener("submit", async (event) => {
    event.preventDefault();
    if (button.disabled) return;
    button.disabled = true;
    button.textContent = options.busy;
    status.textContent = "";
    status.classList.remove("error");
    try {
      status.textContent = (await options.onSubmit(new FormData(node), node)) ?? "";
    } catch (error) {
      status.textContent = (options.explain ?? message)(error);
      status.classList.add("error");
    } finally {
      button.disabled = false;
      button.textContent = options.submit;
    }
  });
  return node;
}

export function formatDate(iso: string): string {
  return new Date(iso).toLocaleDateString("en-GB", { day: "numeric", month: "long", year: "numeric" });
}
