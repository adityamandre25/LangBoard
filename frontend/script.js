(() => {
  const promptInput = document.getElementById("prompt-input");
  const generateBtn = document.getElementById("generate-btn");
  const regenerateBtn = document.getElementById("regenerate-btn");
  const clearBtn = document.getElementById("clear-btn");
  const canvasFrame = document.getElementById("canvas-frame");
  const emptyState = document.getElementById("empty-state");
  const loadingOverlay = document.getElementById("loading-overlay");
  const errorBanner = document.getElementById("error-banner");
  const errorMessage = document.getElementById("error-message");
  const dismissErrorBtn = document.getElementById("dismiss-error-btn");
  const exampleChips = document.querySelectorAll(".chip[data-prompt]");

  let lastPrompt = "";
  let hasContent = false;
  let isLoading = false;

  function updateControls() {
    generateBtn.disabled = isLoading;
    promptInput.disabled = isLoading;
    regenerateBtn.disabled = isLoading || lastPrompt === "";
    clearBtn.disabled = isLoading || !hasContent;
  }

  function showError(message) {
    errorMessage.textContent = message;
    errorBanner.hidden = false;
  }

  function hideError() {
    errorBanner.hidden = true;
    errorMessage.textContent = "";
  }

  function setLoading(loading) {
    isLoading = loading;
    loadingOverlay.hidden = !loading;
    if (loading) {
      emptyState.hidden = true;
    } else if (!hasContent) {
      emptyState.hidden = false;
    }
    updateControls();
  }

  function renderHTML(html) {
    canvasFrame.srcdoc = html;
    canvasFrame.hidden = false;
    emptyState.hidden = true;
    hasContent = true;
    updateControls();
  }

  function clearCanvas() {
    canvasFrame.srcdoc = "";
    canvasFrame.hidden = true;
    emptyState.hidden = false;
    hasContent = false;
    hideError();
    updateControls();
  }

  async function generateContent(promptText) {
    const trimmed = promptText.trim();
    if (!trimmed) {
      showError("Please enter a topic or prompt before generating.");
      promptInput.focus();
      return;
    }

    hideError();
    setLoading(true);

    try {
      const response = await fetch("/api/generate", {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
        },
        body: JSON.stringify({ prompt: trimmed }),
      });

      const data = await response.json().catch(() => ({}));
      if (!response.ok) {
        throw new Error(data.error || `Request failed with status ${response.status}`);
      }
      if (!data.html) {
        throw new Error("The server returned an empty response.");
      }

      lastPrompt = trimmed;
      renderHTML(data.html);
    } catch (err) {
      showError(err.message || "Failed to generate visual content.");
    } finally {
      setLoading(false);
    }
  }

  generateBtn.addEventListener("click", () => {
    generateContent(promptInput.value);
  });

  regenerateBtn.addEventListener("click", () => {
    if (lastPrompt) {
      promptInput.value = lastPrompt;
      generateContent(lastPrompt);
    }
  });

  clearBtn.addEventListener("click", clearCanvas);
  dismissErrorBtn.addEventListener("click", hideError);

  promptInput.addEventListener("keydown", (event) => {
    if ((event.ctrlKey || event.metaKey) && event.key === "Enter") {
      event.preventDefault();
      generateContent(promptInput.value);
    }
  });

  exampleChips.forEach((chip) => {
    chip.addEventListener("click", () => {
      promptInput.value = chip.dataset.prompt || "";
      promptInput.focus();
    });
  });

  updateControls();
})();
