import { useEffect, useMemo, useRef, useState } from "react";
import {
  AlertTriangle,
  CheckCircle2,
  ChevronDown,
  ChevronRight,
  Clock,
  Eye,
  HardDrive,
  Info,
  Loader2,
  Play,
  Power,
  RefreshCw,
  Sparkles,
} from "lucide-react";
import * as api from "./api";
import { fmtBytes } from "./api";
import type { Category, CleanEvent, DiskInfo, ScanResult, Safety } from "./types";
import { Treemap } from "./components/Treemap";

const safetyMeta: Record<
  Safety,
  { label: string; color: string; ring: string; bg: string; tip: string }
> = {
  always: {
    label: "Safe",
    color: "text-emerald-700",
    ring: "ring-emerald-200",
    bg: "bg-emerald-50",
    tip: "Pure cache. Regenerated automatically.",
  },
  timecost: {
    label: "Re-downloads",
    color: "text-amber-700",
    ring: "ring-amber-200",
    bg: "bg-amber-50",
    tip: "Safe to remove, but regeneration may take time or bandwidth.",
  },
  decision: {
    label: "Your call",
    color: "text-rose-700",
    ring: "ring-rose-200",
    bg: "bg-rose-50",
    tip: "User content. Confirm before clearing.",
  },
};

export default function App() {
  const [scan, setScan] = useState<ScanResult | null>(null);
  const [scanning, setScanning] = useState(false);
  const [scanError, setScanError] = useState<string | null>(null);
  const [selected, setSelected] = useState<Set<string>>(new Set());
  const [running, setRunning] = useState(false);
  const [dryRun, setDryRun] = useState(false);
  const [events, setEvents] = useState<CleanEvent[]>([]);
  const [doneSummary, setDoneSummary] = useState<{ bytes: number; dryRun: boolean } | null>(null);
  const abortRef = useRef<AbortController | null>(null);

  useEffect(() => {
    void doScan();
  }, []);

  // pre-tick defaults from each scan result
  useEffect(() => {
    if (!scan) return;
    setSelected(new Set(scan.categories.filter((c) => c.default && c.bytes > 0).map((c) => c.id)));
  }, [scan]);

  async function doScan() {
    setScanning(true);
    setScanError(null);
    try {
      const s = await api.scan();
      setScan(s);
    } catch (e) {
      setScanError(e instanceof Error ? e.message : String(e));
    } finally {
      setScanning(false);
    }
  }

  async function doClean() {
    if (selected.size === 0 || running) return;
    setEvents([]);
    setDoneSummary(null);
    setRunning(true);
    abortRef.current = new AbortController();
    try {
      await api.clean(
        Array.from(selected),
        dryRun,
        (e) => {
          setEvents((arr) => [...arr, e]);
          if (e.type === "done") {
            setDoneSummary({ bytes: e.bytesFreed ?? 0, dryRun: !!e.dryRun });
          }
        },
        abortRef.current.signal,
      );
    } catch (e) {
      setEvents((arr) => [
        ...arr,
        { type: "error", message: e instanceof Error ? e.message : String(e) },
      ]);
    } finally {
      setRunning(false);
      // re-scan to refresh sizes
      void doScan();
    }
  }

  const totalSelected = useMemo(() => {
    if (!scan) return 0;
    return scan.categories
      .filter((c) => selected.has(c.id))
      .reduce((sum, c) => sum + c.bytes, 0);
  }, [scan, selected]);

  return (
    <div className="min-h-screen flex flex-col">
      <Header disk={scan?.disk ?? null} scanning={scanning} onRescan={doScan} />

      <main className="mx-auto w-full max-w-6xl px-6 py-8 space-y-8 flex-1">
        {scanError && (
          <div className="rounded-xl border border-rose-200 bg-rose-50 p-4 text-sm text-rose-800">
            <strong>Scan failed:</strong> {scanError}
          </div>
        )}

        {scan && (
          <>
            <DiskCard disk={scan.disk} totalReclaim={scan.categories.reduce((s, c) => s + c.bytes, 0)} />
            <TreemapCard categories={scan.categories} />
            <CategoryListCard
              categories={scan.categories}
              selected={selected}
              setSelected={setSelected}
            />
          </>
        )}
      </main>

      <RunFooter
        totalSelected={totalSelected}
        selectedCount={selected.size}
        running={running}
        dryRun={dryRun}
        setDryRun={setDryRun}
        onRun={doClean}
        onCancel={() => abortRef.current?.abort()}
      />

      {(events.length > 0 || running) && (
        <ProgressDrawer
          events={events}
          running={running}
          done={doneSummary}
          categories={scan?.categories ?? []}
          onClose={() => {
            setEvents([]);
            setDoneSummary(null);
          }}
        />
      )}
    </div>
  );
}

// ─────────────────────────────────────────────────────────────────────────────

function Header({
  disk,
  scanning,
  onRescan,
}: {
  disk: DiskInfo | null;
  scanning: boolean;
  onRescan: () => void;
}) {
  return (
    <header className="border-b border-stone-200 bg-white/80 backdrop-blur sticky top-0 z-10">
      <div className="mx-auto max-w-6xl px-6 py-4 flex items-center justify-between">
        <div className="flex items-center gap-3">
          <div className="size-9 rounded-xl bg-gradient-to-br from-sky-500 to-violet-500 flex items-center justify-center text-white">
            <Sparkles className="size-5" />
          </div>
          <div>
            <h1 className="font-semibold text-lg leading-tight">MacBroom</h1>
            <p className="text-xs text-stone-500 leading-tight">Reclaim disk space, safely</p>
          </div>
        </div>
        <div className="flex items-center gap-2">
          <button
            onClick={onRescan}
            disabled={scanning}
            className="inline-flex items-center gap-2 rounded-lg border border-stone-200 bg-white px-3 py-2 text-sm hover:bg-stone-50 disabled:opacity-50"
          >
            {scanning ? <Loader2 className="size-4 animate-spin" /> : <RefreshCw className="size-4" />}
            Rescan
          </button>
          <button
            onClick={async () => {
              if (!confirm("Quit MacBroom? You'll need to relaunch to use it again.")) return;
              await api.quit();
              setTimeout(() => window.close(), 300);
            }}
            className="inline-flex items-center gap-2 rounded-lg border border-stone-200 bg-white px-3 py-2 text-sm text-stone-600 hover:bg-rose-50 hover:text-rose-700 hover:border-rose-200"
            title="Quit MacBroom"
          >
            <Power className="size-4" />
          </button>
        </div>
      </div>
    </header>
  );
}

function DiskCard({ disk, totalReclaim }: { disk: DiskInfo; totalReclaim: number }) {
  const used = disk.usedBytes;
  const total = disk.totalBytes;
  const free = disk.freeBytes;
  const usedPct = (used / total) * 100;
  const reclaimPct = Math.min((totalReclaim / total) * 100, 100 - usedPct);
  return (
    <section className="rounded-2xl border border-stone-200 bg-white p-6 shadow-sm">
      <div className="flex items-start justify-between mb-4">
        <div>
          <div className="flex items-center gap-2 text-stone-500 text-sm">
            <HardDrive className="size-4" />
            Boot volume
          </div>
          <h2 className="text-2xl font-semibold mt-1 tabular">
            {fmtBytes(free)} <span className="text-stone-400 font-normal text-base">free of {fmtBytes(total)}</span>
          </h2>
        </div>
        <div className="text-right">
          <div className="text-xs text-stone-500">Reclaimable</div>
          <div className="text-lg font-semibold text-emerald-700 tabular">~{fmtBytes(totalReclaim)}</div>
        </div>
      </div>
      <div className="relative h-3 rounded-full bg-stone-100 overflow-hidden">
        <div
          className="absolute inset-y-0 left-0 bg-stone-400"
          style={{ width: `${usedPct - reclaimPct}%` }}
        />
        <div
          className="absolute inset-y-0 bg-emerald-400"
          style={{ left: `${usedPct - reclaimPct}%`, width: `${reclaimPct}%` }}
        />
      </div>
      <div className="flex items-center gap-4 mt-3 text-xs text-stone-500">
        <Legend dot="bg-stone-400" label={`Used ${fmtBytes(used - totalReclaim)}`} />
        <Legend dot="bg-emerald-400" label={`Reclaimable ${fmtBytes(totalReclaim)}`} />
        <Legend dot="bg-stone-200" label={`Free ${fmtBytes(free)}`} />
      </div>
    </section>
  );
}

function Legend({ dot, label }: { dot: string; label: string }) {
  return (
    <div className="inline-flex items-center gap-1.5">
      <span className={`size-2 rounded-full ${dot}`} />
      {label}
    </div>
  );
}

function TreemapCard({ categories }: { categories: Category[] }) {
  const data = useMemo(
    () =>
      categories
        .filter((c) => c.bytes > 0)
        .map((c) => ({
          name: c.name,
          group: c.group,
          size: c.bytes,
          safety: c.safety,
        })),
    [categories],
  );
  if (data.length === 0) {
    return (
      <section className="rounded-2xl border border-stone-200 bg-white p-6 shadow-sm">
        <h3 className="font-semibold mb-2">Where the reclaimable space is</h3>
        <p className="text-sm text-stone-500">Nothing reclaimable detected. You're already tidy.</p>
      </section>
    );
  }
  return (
    <section className="rounded-2xl border border-stone-200 bg-white p-6 shadow-sm">
      <div className="flex items-center justify-between mb-3">
        <h3 className="font-semibold">Where the reclaimable space is</h3>
        <span className="text-xs text-stone-500">hover for details</span>
      </div>
      <Treemap data={data} />
    </section>
  );
}

function CategoryListCard({
  categories,
  selected,
  setSelected,
}: {
  categories: Category[];
  selected: Set<string>;
  setSelected: (s: Set<string>) => void;
}) {
  const groups = useMemo(() => {
    const m = new Map<string, Category[]>();
    for (const c of categories) {
      if (!m.has(c.group)) m.set(c.group, []);
      m.get(c.group)!.push(c);
    }
    for (const arr of m.values()) arr.sort((a, b) => b.bytes - a.bytes);
    return Array.from(m.entries());
  }, [categories]);

  function toggle(id: string) {
    const n = new Set(selected);
    if (n.has(id)) n.delete(id);
    else n.add(id);
    setSelected(n);
  }
  function toggleGroup(group: string) {
    const items = categories.filter((c) => c.group === group && c.bytes > 0);
    const allOn = items.every((c) => selected.has(c.id));
    const n = new Set(selected);
    for (const c of items) {
      if (allOn) n.delete(c.id);
      else n.add(c.id);
    }
    setSelected(n);
  }

  return (
    <section className="rounded-2xl border border-stone-200 bg-white shadow-sm overflow-hidden">
      <div className="px-6 py-4 border-b border-stone-100 flex items-center justify-between">
        <h3 className="font-semibold">Categories</h3>
        <div className="flex items-center gap-3 text-xs text-stone-500">
          <span className="inline-flex items-center gap-1">
            <span className="size-2 rounded-full bg-emerald-400" /> Safe
          </span>
          <span className="inline-flex items-center gap-1">
            <span className="size-2 rounded-full bg-amber-400" /> Re-downloads
          </span>
          <span className="inline-flex items-center gap-1">
            <span className="size-2 rounded-full bg-rose-400" /> Your call
          </span>
        </div>
      </div>
      <div className="divide-y divide-stone-100">
        {groups.map(([group, items]) => (
          <GroupSection
            key={group}
            group={group}
            items={items}
            selected={selected}
            toggle={toggle}
            toggleGroup={() => toggleGroup(group)}
          />
        ))}
      </div>
    </section>
  );
}

function GroupSection({
  group,
  items,
  selected,
  toggle,
  toggleGroup,
}: {
  group: string;
  items: Category[];
  selected: Set<string>;
  toggle: (id: string) => void;
  toggleGroup: () => void;
}) {
  const [open, setOpen] = useState(true);
  const total = items.reduce((s, c) => s + c.bytes, 0);
  const groupSelected = items.filter((c) => selected.has(c.id) && c.bytes > 0);
  const allOn = items.filter((c) => c.bytes > 0).every((c) => selected.has(c.id));
  const someOn = groupSelected.length > 0 && !allOn;

  return (
    <div>
      <button
        onClick={() => setOpen((v) => !v)}
        className="w-full px-6 py-3 flex items-center gap-3 hover:bg-stone-50 text-left"
      >
        {open ? <ChevronDown className="size-4 text-stone-400" /> : <ChevronRight className="size-4 text-stone-400" />}
        <input
          type="checkbox"
          className="size-4 accent-stone-900"
          checked={allOn && items.some((c) => c.bytes > 0)}
          ref={(el) => {
            if (el) el.indeterminate = someOn;
          }}
          onChange={(e) => {
            e.stopPropagation();
            toggleGroup();
          }}
          onClick={(e) => e.stopPropagation()}
        />
        <span className="font-medium">{group}</span>
        <span className="ml-auto tabular text-sm text-stone-500">{fmtBytes(total)}</span>
      </button>
      {open && (
        <div className="bg-stone-50/50">
          {items.map((c) => (
            <CategoryRow key={c.id} cat={c} checked={selected.has(c.id)} onToggle={() => toggle(c.id)} />
          ))}
        </div>
      )}
    </div>
  );
}

function CategoryRow({
  cat,
  checked,
  onToggle,
}: {
  cat: Category;
  checked: boolean;
  onToggle: () => void;
}) {
  const [open, setOpen] = useState(false);
  const meta = safetyMeta[cat.safety];
  const empty = cat.bytes === 0 && cat.items === 0;

  return (
    <div className={`px-6 py-3 ${empty ? "opacity-50" : ""}`}>
      <div className="flex items-center gap-3">
        <input
          type="checkbox"
          checked={checked}
          disabled={empty}
          onChange={onToggle}
          className="size-4 accent-stone-900"
        />
        <button
          onClick={() => setOpen((v) => !v)}
          className="flex-1 text-left flex items-center gap-2"
          disabled={empty}
        >
          <span className="text-sm">{cat.name}</span>
          <span
            className={`text-[10px] uppercase tracking-wider px-1.5 py-0.5 rounded-full ring-1 ${meta.color} ${meta.ring} ${meta.bg}`}
          >
            {meta.label}
          </span>
          {empty && <span className="text-[10px] text-stone-400">nothing to do</span>}
        </button>
        <span className="tabular text-sm text-stone-700">{fmtBytes(cat.bytes)}</span>
        {!empty && (
          <button
            onClick={() => setOpen((v) => !v)}
            className="text-stone-400 hover:text-stone-700"
            aria-label="details"
          >
            {open ? <ChevronDown className="size-4" /> : <ChevronRight className="size-4" />}
          </button>
        )}
      </div>
      {open && !empty && (
        <div className="mt-2 ml-7 pl-3 border-l border-stone-200 text-sm text-stone-600 space-y-2">
          <p className="flex items-start gap-2">
            <Info className="size-4 mt-0.5 text-stone-400 shrink-0" />
            {cat.description}
          </p>
          {cat.matches.length > 0 && (
            <details className="text-xs">
              <summary className="cursor-pointer text-stone-500 hover:text-stone-800">
                {cat.items === cat.matches.length
                  ? `${cat.items} item${cat.items === 1 ? "" : "s"}`
                  : `top ${cat.matches.length} of ${cat.items} items`}
              </summary>
              <ul className="mt-2 space-y-1 font-mono text-[11px] tabular text-stone-500">
                {cat.matches.slice(0, 20).map((m) => (
                  <li key={m.path} className="flex items-center gap-2">
                    <span className="w-16 text-right">{fmtBytes(m.bytes)}</span>
                    <span className="truncate">{m.path}</span>
                  </li>
                ))}
              </ul>
            </details>
          )}
        </div>
      )}
    </div>
  );
}

function RunFooter({
  totalSelected,
  selectedCount,
  running,
  dryRun,
  setDryRun,
  onRun,
  onCancel,
}: {
  totalSelected: number;
  selectedCount: number;
  running: boolean;
  dryRun: boolean;
  setDryRun: (v: boolean) => void;
  onRun: () => void;
  onCancel: () => void;
}) {
  return (
    <div className="sticky bottom-0 z-20 border-t border-stone-200 bg-white/95 backdrop-blur">
      <div className="mx-auto max-w-6xl px-6 py-3 flex items-center gap-4">
        <div className="text-sm">
          <div className="font-medium">
            {selectedCount === 0 ? "Nothing selected" : `${selectedCount} categories selected`}
          </div>
          <div className="text-xs text-stone-500 tabular">~{fmtBytes(totalSelected)} reclaimable</div>
        </div>
        <div className="ml-auto flex items-center gap-3">
          <label className="inline-flex items-center gap-2 text-sm text-stone-600 cursor-pointer">
            <input type="checkbox" checked={dryRun} onChange={(e) => setDryRun(e.target.checked)} className="accent-stone-900" />
            <Eye className="size-4" />
            Dry run
          </label>
          {running ? (
            <button
              onClick={onCancel}
              className="inline-flex items-center gap-2 rounded-lg bg-stone-200 px-4 py-2 text-sm font-medium hover:bg-stone-300"
            >
              <Loader2 className="size-4 animate-spin" />
              Cancel
            </button>
          ) : (
            <button
              onClick={onRun}
              disabled={selectedCount === 0}
              className="inline-flex items-center gap-2 rounded-lg bg-stone-900 px-4 py-2 text-sm font-medium text-white hover:bg-stone-800 disabled:opacity-40"
            >
              {dryRun ? <Eye className="size-4" /> : <Play className="size-4" />}
              {dryRun ? "Preview" : "Clean now"}
            </button>
          )}
        </div>
      </div>
    </div>
  );
}

function ProgressDrawer({
  events,
  running,
  done,
  categories,
  onClose,
}: {
  events: CleanEvent[];
  running: boolean;
  done: { bytes: number; dryRun: boolean } | null;
  categories: Category[];
  onClose: () => void;
}) {
  const ref = useRef<HTMLDivElement>(null);
  useEffect(() => {
    ref.current?.scrollTo({ top: ref.current.scrollHeight });
  }, [events.length]);

  const catName = (id?: string) =>
    categories.find((c) => c.id === id)?.name ?? id ?? "(unknown)";

  return (
    <div className="fixed inset-x-0 bottom-0 z-30">
      <div className="mx-auto max-w-6xl px-6 pb-4">
        <div className="rounded-2xl border border-stone-200 bg-white shadow-2xl overflow-hidden">
          <div className="px-4 py-3 border-b border-stone-100 flex items-center gap-3">
            {running ? (
              <Loader2 className="size-4 animate-spin text-stone-500" />
            ) : done ? (
              done.dryRun ? (
                <Eye className="size-4 text-amber-600" />
              ) : (
                <CheckCircle2 className="size-4 text-emerald-600" />
              )
            ) : (
              <Clock className="size-4 text-stone-400" />
            )}
            <h4 className="font-medium text-sm">
              {running
                ? "Cleaning..."
                : done
                ? done.dryRun
                  ? `Preview: ~${fmtBytes(done.bytes)} would be reclaimed`
                  : `Done — reclaimed ${fmtBytes(done.bytes)}`
                : "Idle"}
            </h4>
            {!running && (
              <button
                onClick={onClose}
                className="ml-auto text-xs text-stone-500 hover:text-stone-900"
              >
                Dismiss
              </button>
            )}
          </div>
          <div
            ref={ref}
            className="px-4 py-3 max-h-44 overflow-y-auto font-mono text-[11px] tabular text-stone-600 space-y-0.5"
          >
            {events.map((e, i) => (
              <EventLine key={i} e={e} catName={catName} />
            ))}
            {events.length === 0 && <div className="text-stone-400">waiting for events...</div>}
          </div>
        </div>
      </div>
    </div>
  );
}

function EventLine({ e, catName }: { e: CleanEvent; catName: (id?: string) => string }) {
  if (e.type === "error") {
    return (
      <div className="text-rose-600 flex items-start gap-2">
        <AlertTriangle className="size-3 mt-0.5 shrink-0" />
        <span>
          {e.categoryId && <strong>{catName(e.categoryId)}: </strong>}
          {e.message}
        </span>
      </div>
    );
  }
  if (e.type === "category") {
    return (
      <div className="text-stone-700 font-medium">
        ▸ {catName(e.categoryId)}
        {e.bytesFreed != null && ` — ${e.dryRun ? "would free" : "freed"} ${fmtBytes(e.bytesFreed)}`}
      </div>
    );
  }
  if (e.type === "item") {
    return (
      <div>
        <span className="inline-block w-16 text-right pr-2">{e.bytes ? fmtBytes(e.bytes) : ""}</span>
        <span className="text-stone-400">{e.dryRun ? "would remove" : "removed"} </span>
        <span className="truncate">{e.path}</span>
      </div>
    );
  }
  if (e.type === "log") {
    return <div className="text-stone-500 whitespace-pre-wrap">{e.message}</div>;
  }
  if (e.type === "done") {
    return (
      <div className="text-emerald-700 font-medium">
        ✓ {e.dryRun ? "Preview complete" : "Cleanup complete"} — {fmtBytes(e.bytesFreed ?? 0)}
      </div>
    );
  }
  return null;
}
