import dark from "../assets/grain-dark.png?url";
import light from "../assets/grain-light.png?url";

/** Where Starlight's theme menu keeps the choice, which the docs and this page share. */
const KEY = "starlight-theme";

/** The theme somebody picked, or undefined when the page follows the system. */
function picked(): string | undefined {
  try {
    const theme = localStorage.getItem(KEY);
    return theme === "light" || theme === "dark" ? theme : undefined;
  } catch {
    return undefined;
  }
}

/** Shows the theme switch, which needs JavaScript, and makes it work. */
export function start() {
  const button = document.querySelector<HTMLButtonElement>(".theme");
  const name = button?.querySelector("b");
  if (!button || !name) return;
  const system = window.matchMedia("(prefers-color-scheme: dark)");
  const root = document.documentElement;
  /** The theme the button switches to. */
  const other = () =>
    (picked() ?? (system.matches ? "dark" : "light")) === "dark" ? "light" : "dark";

  const show = () => {
    const theme = picked();
    if (theme) root.dataset.theme = theme;
    else delete root.dataset.theme;
    name.textContent = other() === "dark" ? "Dark" : "Light";
  };

  button.addEventListener("click", () => {
    const theme = other();
    try {
      localStorage.setItem(KEY, theme);
    } catch {
      // Without storage the choice cannot last or be shared, so there is nothing to switch.
      return;
    }
    show();
  });

  // The other theme's paper would otherwise arrive a moment after its colors.
  const fetchPaper = () => {
    for (const src of [light, dark]) new Image().src = src;
  };
  button.addEventListener("pointerenter", fetchPaper, { once: true });
  button.addEventListener("focus", fetchPaper, { once: true });

  // The choice can change in the docs' menu, in another tab, or before the browser's Back button
  // brings this page back as it was.
  system.addEventListener("change", show);
  window.addEventListener("storage", show);
  window.addEventListener("pageshow", show);
  show();
  button.hidden = false;
}
