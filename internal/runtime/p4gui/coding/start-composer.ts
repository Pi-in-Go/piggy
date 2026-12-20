// Port of apps/p4/plugins/coding/start-composer.tsx.
// Centered "What do you want to do?" start block with PlacePicker, location label, model selector, and composer form.

import { createIcon, el } from "./dom.ts";
import { renderPlacePicker } from "./place-picker.ts";
import { type CodingShellLike, MSG, type PlaceOption, type WorkspaceId } from "./types.ts";

export interface StartComposerOptions {
  root: WorkspaceId;
  place: WorkspaceId;
  places: readonly PlaceOption[];
  shell: CodingShellLike;
  narrow?: boolean;
  models?: ReadonlyArray<{ id: string; name?: string }>;
  activeModel?: string;
  onCreated?: (sessionId: string, prompt: string, place: WorkspaceId) => void;
}

export function renderStartComposer(opts: StartComposerOptions): HTMLElement {
  let selectedPlace = opts.place;
  const models = opts.models ?? opts.shell.getState?.()?.models ?? [];
  let selectedModel = opts.activeModel ?? opts.shell.getState?.()?.activeModel ?? (models[0]?.id || "");
  let sending = false;

  const container = el("div", {
    className: "pgc-start-composer",
    dataset: { codingStartComposer: opts.place },
  });

  const head = el("div", { className: "pgc-start-head" });
  const mark = el("div", {
    className: "pgc-start-mark",
    attrs: { "aria-hidden": "true" },
    text: "π",
  });
  const heading = el("h2", { className: "pgc-start-heading", text: MSG.whatToDo });

  const placesBar = el("div", { className: "pgc-start-places" });
  const placePicker = renderPlacePicker({
    root: opts.root,
    value: selectedPlace,
    places: opts.places,
    narrow: opts.narrow,
    onChange: (next) => {
      selectedPlace = next;
      const matched = opts.places.find((p) => p.workspace === next);
      locLabel.textContent = matched?.path || matched?.name || next;
    },
  });
  const initialPlace = opts.places.find((p) => p.workspace === selectedPlace);
  const locLabel = el("span", {
    className: "pgc-start-location",
    dataset: { codingStartLocation: "" },
    text: initialPlace?.path || initialPlace?.name || opts.shell.getState?.()?.cwd || "Global",
  });
  placesBar.append(placePicker, locLabel);
  head.append(mark, heading, placesBar);

  const errorBox = el("div", {
    className: "pgc-error-line",
    attrs: { role: "alert" },
    dataset: { codingStartError: "" },
  });
  errorBox.hidden = true;

  const form = el("form", {
    className: "pgc-composer-card",
    dataset: { codingStartForm: "" },
  });
  const textarea = el("textarea", {
    className: "pgc-composer-input",
    attrs: {
      rows: "3",
      placeholder: MSG.startPromptPlaceholder,
      "aria-label": MSG.whatToDo,
    },
    dataset: { codingStartInput: "" },
  });

  const footer = el("div", { className: "pgc-composer-footer" });
  const modelSelect = el("select", {
    className: "pgc-select pgc-model-select",
    attrs: { "aria-label": "Model" },
    dataset: { codingStartModel: "" },
  });
  if (models.length === 0) {
    modelSelect.appendChild(el("option", { attrs: { value: "" }, text: "Choose a model" }));
  } else {
    for (const m of models) {
      const opt = el("option", { attrs: { value: m.id }, text: m.name || m.id });
      if (m.id === selectedModel) opt.selected = true;
      modelSelect.appendChild(opt);
    }
    modelSelect.value = selectedModel;
  }
  modelSelect.addEventListener("change", () => {
    selectedModel = modelSelect.value;
    opts.shell.setModel?.(selectedModel);
  });

  const submitBtn = el("button", {
    className: "pgc-btn pgc-btn-primary pgc-start-send",
    attrs: { type: "submit" },
    dataset: { codingStartSend: "" },
    children: [createIcon("send"), el("span", { text: MSG.send })],
  });

  footer.append(modelSelect, submitBtn);
  form.append(textarea, footer);

  const doSubmit = async () => {
    if (sending) return;
    const text = textarea.value.trim();
    if (!text) return;
    if (models.length > 0 && !selectedModel) {
      errorBox.textContent = MSG.chooseModelFirst;
      errorBox.hidden = false;
      return;
    }

    errorBox.hidden = true;
    errorBox.textContent = "";
    sending = true;
    submitBtn.disabled = true;
    submitBtn.setAttribute("disabled", "");

    const matchedPlace = opts.places.find((p) => p.workspace === selectedPlace);
    const cwd = matchedPlace?.path || matchedPlace?.workspace || opts.shell.getState?.()?.cwd || "";

    try {
      let convId = "";
      if (typeof opts.shell.createDurableConversation === "function") {
        const title = text.slice(0, 60) || MSG.sessionName;
        const conv = await opts.shell.createDurableConversation({
          title,
          model: selectedModel || undefined,
          cwd: cwd && cwd !== "pi" ? cwd : undefined,
        });
        convId = conv?.id || "";
      }
      if (typeof opts.shell.sendPrompt === "function") {
        await opts.shell.sendPrompt(text, {
          cwd: cwd && cwd !== "pi" ? cwd : undefined,
          model: selectedModel || undefined,
          durableConversationId: convId || undefined,
        });
      }
      textarea.value = "";
      opts.onCreated?.(convId || selectedPlace, text, selectedPlace);
    } catch (err: any) {
      errorBox.textContent = String(err?.message || err || MSG.cantStartHere);
      errorBox.hidden = false;
    } finally {
      sending = false;
      submitBtn.disabled = false;
      submitBtn.removeAttribute("disabled");
    }
  };

  form.addEventListener("submit", (ev) => {
    ev.preventDefault();
    void doSubmit();
  });
  textarea.addEventListener("keydown", (ev: Event) => {
    const ke = ev as KeyboardEvent;
    if (ke.key === "Enter" && !ke.shiftKey) {
      ke.preventDefault();
      void doSubmit();
    }
  });

  container.append(head, errorBox, form);
  return container;
}
