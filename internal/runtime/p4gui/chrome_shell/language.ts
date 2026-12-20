// Port of apps/p4/plugins/chrome/language.tsx
// LanguagePicker supporting system | en | de + extra installed catalog locales, preserving unavailable saved tags.

import { type LocaleChoice, type Translator, el, makeTranslator } from "./types.ts";

export interface LanguageShellLike {
  getLocale?: () => string;
  setLocale?: (locale: LocaleChoice) => Promise<unknown>;
  apiFetch?: <T = unknown>(path: string) => Promise<T>;
}

export interface LanguagePickerOptions {
  shell?: LanguageShellLike;
  locales?: string[];
  initial?: string;
  t?: Translator;
  onChange?: (locale: string, deCatalog?: Record<string, string>) => void;
}

export interface LanguagePickerHandle {
  element: HTMLElement;
  setValue(locale: string): void;
  getValue(): string;
}

function displayLabelFor(locale: string): string {
  try {
    if (typeof Intl !== "undefined" && typeof Intl.DisplayNames === "function") {
      return new Intl.DisplayNames([locale], { type: "language" }).of(locale) ?? locale;
    }
  } catch {
    // Tags with extensions or unsupported locales fall back to the tag itself.
  }
  return locale === "en" ? "English" : locale === "de" ? "Deutsch" : locale;
}

function canonicalLocale(tag: string): string {
  try {
    if (typeof Intl !== "undefined" && typeof Intl.getCanonicalLocales === "function") {
      return Intl.getCanonicalLocales(tag)[0] ?? tag;
    }
  } catch {
    // Keep raw saved tag when Intl rejects it.
  }
  return tag;
}

export function createLanguagePicker(opts: LanguagePickerOptions = {}): LanguagePickerHandle {
  const t = opts.t ?? makeTranslator("en");
  const offered = Array.from(new Set(["en", "de", ...(opts.locales ?? [])])).filter(Boolean);
  const items: Array<{ value: string; label: string }> = [
    { value: "system", label: t("browserLanguage") },
    ...offered.map((code) => ({ value: code, label: displayLabelFor(code) })),
  ];

  let selected = opts.initial ?? opts.shell?.getLocale?.() ?? "system";
  if (!selected) selected = "system";
  if (selected !== "system") {
    const canon = canonicalLocale(selected);
    if (items.some((item) => item.value === canon)) {
      selected = canon;
    } else {
      items.push({ value: selected, label: `${selected} (not available)` });
    }
  }

  const wrap = el("label", { className: "pg-cs-field" });
  wrap.appendChild(el("span", { text: t("language") }));

  const select = el("select", {
    className: "pg-cs-select",
    attrs: {
      "aria-label": t("language"),
      "data-preference-choice": "language",
    },
  });
  for (const item of items) {
    const opt = el("option", {
      text: item.label,
      attrs: { value: item.value, "data-preference-option": item.value },
    });
    if (item.value === selected) opt.setAttribute("selected", "selected");
    select.appendChild(opt);
  }
  select.value = selected;

  const errLine = el("span", { className: "pg-cs-error-line pg-cs-hidden", attrs: { role: "alert" } });

  select.addEventListener("change", async () => {
    const next = select.value || "system";
    errLine.classList.add("pg-cs-hidden");
    select.disabled = true;
    try {
      selected = next;
      if (typeof document !== "undefined" && document.documentElement) {
        if (next === "system") document.documentElement.setAttribute("lang", "en");
        else document.documentElement.setAttribute("lang", next);
      }
      let deCatalog: Record<string, string> | undefined;
      if (next === "de" && opts.shell?.apiFetch) {
        try {
          const res = await opts.shell.apiFetch<{ messages?: Record<string, string> }>("/api/i18n/de?namespace=p4.chrome");
          if (res && res.messages) deCatalog = res.messages;
        } catch {
          // Offline or unauthenticated fallback uses embedded German labels.
        }
      }
      if ((next === "en" || next === "de" || next === "system") && opts.shell?.setLocale) {
        await opts.shell.setLocale(next);
      }
      opts.onChange?.(next, deCatalog);
    } catch (err) {
      errLine.textContent = err instanceof Error ? err.message : "Failed to change language";
      errLine.classList.remove("pg-cs-hidden");
    } finally {
      select.disabled = false;
    }
  });

  wrap.appendChild(select);
  wrap.appendChild(errLine);

  return {
    element: wrap,
    setValue(next: string) {
      selected = next || "system";
      select.value = selected;
    },
    getValue: () => selected,
  };
}
