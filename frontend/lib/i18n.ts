// Supported locales and Accept-Language negotiation (spec 003). Safe to import anywhere.

export const locales = ["en", "pt-BR"] as const;
export type Locale = (typeof locales)[number];
export const defaultLocale: Locale = "en";

export function hasLocale(value: string): value is Locale {
  return (locales as readonly string[]).includes(value);
}

// Picks the supported locale that best matches an Accept-Language header, honouring
// quality values. Any "pt" tag maps to pt-BR and any "en" tag to en.
export function negotiateLocale(header: string | null): Locale {
  let best: Locale = defaultLocale;
  let bestQuality = 0;

  for (const part of (header ?? "").split(",")) {
    const [rawTag, ...params] = part.trim().split(";");
    let quality = 1;
    for (const param of params) {
      const [key, value] = param.trim().split("=");
      if (key === "q") quality = Number(value);
    }
    if (Number.isNaN(quality)) continue;

    const language = rawTag.trim().toLowerCase().split("-")[0];
    const locale: Locale | null =
      language === "pt" ? "pt-BR" : language === "en" || language === "*" ? "en" : null;

    if (locale && quality > bestQuality) {
      best = locale;
      bestQuality = quality;
    }
  }

  return best;
}

// Fills "{name}" placeholders in a dictionary string.
export function interpolate(template: string, values: Record<string, string>): string {
  return template.replace(/\{(\w+)\}/g, (match, key: string) => values[key] ?? match);
}
