(() => {
  const libraryURL = new URL("mermaid-12.3.0.min.js", document.currentScript.src);
  const selector = 'pre[class~="mermaid" i], div[class~="mermaid" i], pre:not([class~="mermaid" i]) > code[class~="language-mermaid" i]';

  function needsRendering(node) {
    return node.isConnected && !node.closest("[data-processed]") && !node.querySelector("svg");
  }

  function loadMermaid() {
    return new Promise((resolve, reject) => {
      const script = document.createElement("script");
      script.src = libraryURL;
      script.onload = () => resolve(window.mermaid);
      script.onerror = reject;
      document.head.append(script);
    });
  }

  async function renderDiagrams() {
    // A standalone HTML document can supply its own renderer and configuration.
    if (window.mermaid) return;

    const diagrams = [...document.querySelectorAll(selector)].filter(needsRendering);
    if (diagrams.length === 0) return;

    let mermaid;
    try {
      mermaid = await loadMermaid();
    } catch {
      return;
    }

    const dark = getComputedStyle(document.documentElement).colorScheme === "dark";
    mermaid.initialize({
      startOnLoad: false,
      securityLevel: "strict",
      theme: dark ? "dark" : "default",
      suppressErrorRendering: true,
    });
    await document.fonts.ready;

    for (const [index, node] of diagrams.entries()) {
      const source = node.tagName === "CODE" ? node.parentElement : node;
      if (!source || !needsRendering(source)) continue;

      const mount = document.createElement("div");
      source.after(mount);
      try {
        const { svg } = await mermaid.render(`preview-mermaid-${index}`, node.textContent, mount);
        if (needsRendering(source)) {
          source.innerHTML = svg;
          source.classList.add("preview-mermaid");
          source.dataset.processed = "true";
        }
      } catch {
        const message = document.createElement("p");
        message.textContent = "Mermaid could not render this diagram.";
        source.before(message);
      } finally {
        mount.remove();
      }
    }
  }

  window.addEventListener("load", renderDiagrams, { once: true });
})();
