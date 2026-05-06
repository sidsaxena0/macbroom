import type { CleanEvent, HistoryEntry, ScanResult } from "./types";

export async function scan(): Promise<ScanResult> {
  const r = await fetch("/api/scan");
  if (!r.ok) throw new Error(`scan failed: ${r.status}`);
  return r.json();
}

export async function quit(): Promise<void> {
  await fetch("/api/quit", { method: "POST" });
}

export async function history(): Promise<HistoryEntry[]> {
  const r = await fetch("/api/history");
  if (!r.ok) throw new Error(`history failed: ${r.status}`);
  return (await r.json()) ?? [];
}

/**
 * Stream cleanup events. Uses fetch with a streamed body — POST + SSE-style.
 * Calls onEvent for each event. Resolves when the stream ends.
 */
export async function clean(
  ids: string[],
  dryRun: boolean,
  onEvent: (e: CleanEvent) => void,
  signal?: AbortSignal,
): Promise<void> {
  const r = await fetch("/api/clean", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ ids, dryRun }),
    signal,
  });
  if (!r.ok || !r.body) throw new Error(`clean failed: ${r.status}`);

  const reader = r.body.getReader();
  const dec = new TextDecoder();
  let buffer = "";
  for (;;) {
    const { value, done } = await reader.read();
    if (done) break;
    buffer += dec.decode(value, { stream: true });
    let nl;
    while ((nl = buffer.indexOf("\n\n")) !== -1) {
      const block = buffer.slice(0, nl);
      buffer = buffer.slice(nl + 2);
      for (const line of block.split("\n")) {
        if (!line.startsWith("data: ")) continue;
        try {
          onEvent(JSON.parse(line.slice(6)) as CleanEvent);
        } catch {
          // ignore parse errors
        }
      }
    }
  }
}

export function fmtBytes(b: number): string {
  if (b < 1024) return `${b} B`;
  const units = ["KB", "MB", "GB", "TB"];
  let v = b / 1024;
  let i = 0;
  while (v >= 1024 && i < units.length - 1) {
    v /= 1024;
    i++;
  }
  return `${v.toFixed(v >= 100 ? 0 : v >= 10 ? 1 : 2)} ${units[i]}`;
}
