// Lightweight CSS-grid treemap. We compute squarified-ish layouts ourselves.
// This is dramatically faster than recharts' Treemap (no SVG, no animations,
// no ResponsiveObserver thrash) and looks identical for our use.
import { useEffect, useMemo, useRef, useState } from "react";
import { fmtBytes } from "../api";

interface TreemapDatum {
  name: string;
  group: string;
  size: number;
  safety: "always" | "timecost" | "decision";
}

const safetyFill: Record<TreemapDatum["safety"], string> = {
  always: "#10b981",
  timecost: "#f59e0b",
  decision: "#f43f5e",
};

interface Rect {
  x: number;
  y: number;
  w: number;
  h: number;
  d: TreemapDatum;
}

// squarify: a simple Bruls/Huijing-Wernecke-style squarified treemap.
function squarify(data: TreemapDatum[], W: number, H: number): Rect[] {
  const total = data.reduce((s, d) => s + d.size, 0);
  if (total === 0 || data.length === 0) return [];
  const items = [...data].sort((a, b) => b.size - a.size);
  const out: Rect[] = [];

  // working window
  let x = 0;
  let y = 0;
  let w = W;
  let h = H;

  function worst(row: TreemapDatum[], side: number, scale: number): number {
    if (row.length === 0 || side === 0) return Infinity;
    const sum = row.reduce((s, d) => s + d.size, 0) * scale;
    let r0 = -Infinity;
    let r1 = Infinity;
    for (const d of row) {
      const a = d.size * scale;
      r0 = Math.max(r0, (side * side * a) / (sum * sum));
      r1 = Math.min(r1, (sum * sum) / (side * side * a));
    }
    return Math.max(r0, 1 / r1);
  }

  function layoutRow(row: TreemapDatum[], side: number, scale: number) {
    const sum = row.reduce((s, d) => s + d.size, 0) * scale;
    if (w >= h) {
      // place vertical column at left, width = sum/h
      const colW = sum / side;
      let cy = y;
      for (const d of row) {
        const cellH = (d.size * scale) / colW;
        out.push({ x, y: cy, w: colW, h: cellH, d });
        cy += cellH;
      }
      x += colW;
      w -= colW;
    } else {
      const rowH = sum / side;
      let cx = x;
      for (const d of row) {
        const cellW = (d.size * scale) / rowH;
        out.push({ x: cx, y, w: cellW, h: rowH, d });
        cx += cellW;
      }
      y += rowH;
      h -= rowH;
    }
  }

  let scale = (W * H) / total;
  let row: TreemapDatum[] = [];
  let i = 0;
  while (i < items.length) {
    const side = Math.min(w, h);
    const next = items[i];
    const candidate = [...row, next];
    if (row.length === 0 || worst(candidate, side, scale) <= worst(row, side, scale)) {
      row = candidate;
      i++;
    } else {
      layoutRow(row, side, scale);
      row = [];
    }
  }
  if (row.length > 0) layoutRow(row, Math.min(w, h), scale);

  return out;
}

export function Treemap({ data }: { data: TreemapDatum[] }) {
  const ref = useRef<HTMLDivElement>(null);
  const [size, setSize] = useState({ w: 0, h: 288 });

  // measure once on mount + on window resize
  useEffect(() => {
    if (!ref.current) return;
    const measure = () => {
      const r = ref.current?.getBoundingClientRect();
      if (!r) return;
      setSize((s) => (s.w === r.width ? s : { w: r.width, h: 288 }));
    };
    measure();
    let raf = 0;
    const onResize = () => {
      cancelAnimationFrame(raf);
      raf = requestAnimationFrame(measure);
    };
    window.addEventListener("resize", onResize);
    return () => {
      cancelAnimationFrame(raf);
      window.removeEventListener("resize", onResize);
    };
  }, []);

  const rects = useMemo(() => {
    if (size.w === 0) return [];
    return squarify(data, size.w, size.h);
  }, [data, size.w, size.h]);

  const [hover, setHover] = useState<{ d: TreemapDatum; x: number; y: number } | null>(null);

  if (data.length === 0) return null;

  return (
    <div ref={ref} className="relative h-72 w-full select-none">
      {rects.map((r, i) => {
        const showLabel = r.w > 60 && r.h > 26;
        const showSize = r.w > 80 && r.h > 46;
        const maxChars = Math.floor(r.w / 7);
        const label = r.d.name.length > maxChars ? r.d.name.slice(0, maxChars - 1) + "…" : r.d.name;
        return (
          <div
            key={`${r.d.name}-${i}`}
            className="absolute rounded-md text-white overflow-hidden"
            style={{
              left: r.x,
              top: r.y,
              width: Math.max(0, r.w - 2),
              height: Math.max(0, r.h - 2),
              background: safetyFill[r.d.safety],
              opacity: 0.85,
              transition: "opacity 120ms",
              cursor: "default",
            }}
            onMouseEnter={(e) => setHover({ d: r.d, x: e.clientX, y: e.clientY })}
            onMouseMove={(e) =>
              setHover((h) => (h ? { ...h, x: e.clientX, y: e.clientY } : h))
            }
            onMouseLeave={() => setHover(null)}
          >
            {showLabel && (
              <div className="px-2 pt-1.5 text-[11px] font-medium leading-tight">{label}</div>
            )}
            {showSize && (
              <div className="px-2 text-[10px] opacity-85 tabular leading-tight">
                {fmtBytes(r.d.size)}
              </div>
            )}
          </div>
        );
      })}
      {hover && (
        <div
          className="fixed z-50 pointer-events-none rounded-lg bg-stone-900 text-white text-xs px-3 py-2 shadow-xl"
          style={{ left: hover.x + 12, top: hover.y + 12 }}
        >
          <div className="font-medium">{hover.d.name}</div>
          <div className="text-stone-300 text-[10px]">{hover.d.group}</div>
          <div className="tabular mt-1">{fmtBytes(hover.d.size)}</div>
        </div>
      )}
    </div>
  );
}
