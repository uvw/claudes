/** Shows the Copy buttons, which need JavaScript, and makes them work. */
export function start() {
  const status = document.querySelector("[role=status]");
  for (const button of document.querySelectorAll<HTMLButtonElement>("button[data-copy]")) {
    const label = button.querySelector("span");
    if (!label) continue;
    button.hidden = false;
    let timer: number | undefined;
    button.addEventListener("click", async () => {
      let result = "Copied";
      try {
        await navigator.clipboard.writeText(button.dataset.copy ?? "");
      } catch {
        result = "Couldn’t copy";
      }
      label.textContent = result;
      if (status) status.textContent = result;
      window.clearTimeout(timer);
      timer = window.setTimeout(() => {
        label.textContent = "Copy";
        if (status) status.textContent = "";
      }, 1600);
    });
  }
}
