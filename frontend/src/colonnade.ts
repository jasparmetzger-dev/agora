import { el } from "./dom";

/** The feed drawn as a row of columns: one per video, painted in once it has been played. */
export function colonnade(titles: string[], onPick: (index: number) => void) {
  const played = new Set<number>();
  const columns = titles.map((title, i) => {
    const button = el("button", { type: "button", title, onclick: () => onPick(i) });
    button.setAttribute("aria-label", `Go to ${title || "untitled video"}`);
    return button;
  });
  const count = el("p", {});
  count.setAttribute("role", "status");
  const update = () => (count.textContent = `${played.size} of ${titles.length} played`);
  update();

  return {
    node: el("div", { className: "colonnade" }, el("div", { className: "columns" }, ...columns), count),
    fill(index: number) {
      played.add(index);
      columns[index].classList.add("played");
      update();
    },
  };
}

/** The same drawing as decoration. The style sheet paints up to six columns one after another. */
export function paintedColumns(count: number): HTMLElement {
  const node = el("div", { className: "columns" }, ...Array.from({ length: count }, () => el("span")));
  node.setAttribute("aria-hidden", "true");
  return node;
}
