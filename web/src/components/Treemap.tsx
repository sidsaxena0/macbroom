import { Treemap as RechartsTreemap, ResponsiveContainer, Tooltip } from "recharts";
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

export function Treemap({ data }: { data: TreemapDatum[] }) {
  if (data.length === 0) return null;
  return (
    <div className="h-72">
      <ResponsiveContainer>
        <RechartsTreemap
          data={data}
          dataKey="size"
          nameKey="name"
          stroke="#fff"
          content={<TreemapTile />}
        >
          <Tooltip
            content={({ payload }) => {
              if (!payload || payload.length === 0) return null;
              const d = payload[0].payload as TreemapDatum;
              return (
                <div className="rounded-lg bg-stone-900 text-white text-xs px-3 py-2 shadow-xl">
                  <div className="font-medium">{d.name}</div>
                  <div className="text-stone-300 text-[10px]">{d.group}</div>
                  <div className="tabular mt-1">{fmtBytes(d.size)}</div>
                </div>
              );
            }}
          />
        </RechartsTreemap>
      </ResponsiveContainer>
    </div>
  );
}

interface TileProps {
  x?: number;
  y?: number;
  width?: number;
  height?: number;
  name?: string;
  size?: number;
  safety?: TreemapDatum["safety"];
}

function TreemapTile(props: TileProps) {
  const { x = 0, y = 0, width = 0, height = 0, name = "", size = 0, safety = "always" } = props;
  if (width <= 0 || height <= 0) return null;
  const showLabel = width > 60 && height > 30;
  const showSize = width > 80 && height > 50;
  return (
    <g>
      <rect
        x={x}
        y={y}
        width={width}
        height={height}
        fill={safetyFill[safety]}
        opacity={0.8}
        stroke="#fff"
        strokeWidth={1.5}
        rx={4}
      />
      {showLabel && (
        <text
          x={x + 8}
          y={y + 18}
          fill="#fff"
          fontSize={11}
          fontWeight={500}
          style={{ pointerEvents: "none" }}
        >
          {name.length > Math.floor(width / 7) ? name.slice(0, Math.floor(width / 7) - 1) + "…" : name}
        </text>
      )}
      {showSize && (
        <text x={x + 8} y={y + 32} fill="#fff" fontSize={10} opacity={0.85} style={{ pointerEvents: "none" }}>
          {fmtBytes(size)}
        </text>
      )}
    </g>
  );
}
