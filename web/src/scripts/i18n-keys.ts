/**
 * i18n locale key consistency helper.
 *
 * Compares each locale's flattened key set against en.json (the baseline) and reports
 * both missing and extra keys. The CLI (check-i18n-keys.ts) and the Vitest test share
 * this pure logic, so the rule is defined in one place.
 */

export interface KeyDiff {
  missing: string[]; // in baseline, not in target
  extra: string[]; // in target, not in baseline
}

/** Flattens a nested JSON object into "a.b.c" keys. Arrays and primitives count as leaves. */
export function flattenKeys(tree: unknown, prefix = ""): Set<string> {
  const out = new Set<string>();
  if (tree === null || typeof tree !== "object" || Array.isArray(tree)) {
    if (prefix) out.add(prefix);
    return out;
  }
  for (const [key, value] of Object.entries(tree as Record<string, unknown>)) {
    const path = prefix ? `${prefix}.${key}` : key;
    for (const leaf of flattenKeys(value, path)) out.add(leaf);
  }
  return out;
}

/** Returns the sorted missing and extra keys of target relative to baseline. */
export function diffKeys(baseline: Set<string>, target: Set<string>): KeyDiff {
  const missing = [...baseline].filter((k) => !target.has(k)).sort();
  const extra = [...target].filter((k) => !baseline.has(k)).sort();
  return { missing, extra };
}

/** True when there is nothing missing and nothing extra. */
export function isInSync(diff: KeyDiff): boolean {
  return diff.missing.length === 0 && diff.extra.length === 0;
}
