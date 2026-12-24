import { useEffect, useRef, useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { Boxes, ZoomIn } from "lucide-react";
import { api, active, type Job } from "./api";
export const kernels: Record<string, [string, string, number, string]> = {
  "": [
    "Sum of squares",
    "Upper bound",
    2000000,
    "Sum i² across disjoint ranges and verify against n(n + 1)(2n + 1) / 6.",
  ],
  matrix: [
    "Matrix multiplication",
    "Matrix dimension",
    192,
    "Workers compute distinct rows of two seeded square matrices. The coordinator assembles the product in row order.",
  ],
  pi: [
    "Monte Carlo π",
    "Samples",
    2000000,
    "Estimate π from the fraction of seeded points inside a quarter circle. Each partition returns a hit count.",
  ],
  integrate: [
    "Numerical integration",
    "Midpoint intervals",
    2000000,
    "Integrate 4 / (1 + x²) from 0 to 1 using midpoint rectangles and fixed-point partial sums.",
  ],
  sort: [
    "Parallel sort",
    "Integers",
    32768,
    "Sort reproducible chunks of unsigned integers and merge the sorted runs in pairs.",
  ],
  mandelbrot: [
    "Mandelbrot renderer",
    "Image width (px)",
    512,
    "Sixteen independently computed tiles form the image. Colors encode the escape iteration of z² + c.",
  ],
};
const colors = [
  "#409aff",
  "#09ddb6",
  "#ac87ff",
  "#ffc45b",
  "#ed8194",
  "#36cbe6",
  "#ed7aed",
  "#c6dc5a",
];
export function Render({ job }: { job: Job }) {
  const [overlay, show] = useState(true),
    [zoom, scale] = useState(false),
    [error, set] = useState("");
  const count = job.Parts.filter((p) => p.State === "completed").length;
  const q = useQuery({
    queryKey: ["tiles", job.ID, count],
    queryFn: () => api<Job[]>("history?id=" + job.ID),
    gcTime: 5000,
  });
  const canvas = useRef<HTMLCanvasElement>(null);
  const picture = q.data?.[0];
  const ids = [...new Set(job.Parts.map((p) => p.Worker).filter(Boolean))];
  const palette = ids.join(",");
  useEffect(() => {
    if (!picture || !canvas.current) return;
    const ctx = canvas.current.getContext("2d")!;
    const d = picture.N / 4;
    ctx.clearRect(0, 0, d * 4, d * 4);
    picture.Parts.forEach((p, i) => {
      const x = (i % 4) * d,
        y = Math.floor(i / 4) * d;
      if (p.Data) {
        const raw = atob(p.Data),
          img = ctx.createImageData(d, d);
        for (let k = 0; k < raw.length; k++) {
          const n = raw.charCodeAt(k),
            v = Math.log(1 + n) * 1.56;
          const rgb =
            n === picture.Iterations
              ? [4, 7, 26]
              : [
                  12 + 215 * Math.pow(0.5 + 0.5 * Math.sin(v - 1.3), 4),
                  22 + 199 * Math.pow(0.5 + 0.5 * Math.sin(v - 2.2), 2),
                  52 + 197 * (0.5 + 0.5 * Math.sin(v - 1)),
                ];
          img.data.set([...rgb, 255], 4 * k);
        }
        ctx.putImageData(img, x, y);
      }
      if (overlay) {
        const color =
          colors[palette.split(",").indexOf(p.Worker) % colors.length] ||
          "#47546b";
        ctx.strokeStyle = color;
        ctx.lineWidth = 1;
        ctx.strokeRect(x + 0.5, y + 0.5, d - 1, d - 1);
        ctx.fillStyle = "#061020d9";
        ctx.fillRect(x + 2, y + 2, d * 0.66, d * 0.18);
        ctx.fillStyle = color;
        ctx.font = "bold " + d * 0.092 + "px monospace";
        ctx.fillText(
          p.Worker
            ? p.Worker.slice(0, 4) + (p.Attempt > 1 ? " ↻" : "")
            : "queued",
          x + d * 0.05,
          y + d * 0.135,
        );
      }
    });
  }, [picture, palette, overlay]);
  const first = job.Parts[0];
  return (
    <section className="panel">
      <h2>
        <Boxes />
        Tile assembly{" "}
        <small className="ml-auto">
          {count} complete · {16 - count} remaining
        </small>
      </h2>
      <div className="tools">
        <label className="flex items-center gap-2">
          <input
            type="checkbox"
            checked={overlay}
            onChange={(e) => show(e.target.checked)}
          />
          Worker overlay
        </label>
        <button
          className="icon"
          aria-label="Zoom image"
          onClick={() => scale(!zoom)}
        >
          <ZoomIn />
        </button>
        {job.Visual &&
          first.Started &&
          first.State === "running" &&
          first.Attempt === 1 &&
          !job.History.some((e) => e.Event === "injected_disconnect") && (
            <button
              className="danger"
              onClick={() => {
                if (
                  confirm(
                    "Disconnect the worker handling tile 1? Its unfinished tiles will be retried.",
                  )
                )
                  api("demonstrations/" + job.ID + "/interrupt", "POST").catch(
                    (e) => set(String(e)),
                  );
              }}
            >
              Interrupt tile 1
            </button>
          )}
      </div>
      {(error || q.error) && <p role="alert">{error || q.error?.message}</p>}
      <div className="scroll" style={{ maxHeight: 600 }}>
        <canvas
          aria-label="Computed Mandelbrot tiles"
          ref={canvas}
          width={job.N}
          height={job.N}
          style={{
            width: zoom ? "180%" : "100%",
            maxWidth: zoom ? "none" : 560,
            margin: "auto",
            background: "#060d19",
          }}
        />
      </div>
      <div className="tools">
        {ids.map((id, i) => (
          <span key={id} style={{ color: colors[i % colors.length] }}>
            ● {id.slice(0, 4)} ·{" "}
            {
              job.Parts.filter(
                (p) => p.Worker === id && p.State === "completed",
              ).length
            }{" "}
            tiles
          </span>
        ))}
      </div>
      {job.Visual && (
        <p>
          Presentation pacing enabled · 650 ms holds and an 8 s interruption
          window on tile 1. Disable for timing comparisons.
        </p>
      )}
      {job.Verified && (
        <div className="result">
          Verified · {(job.DistributedNS / 1e6).toFixed(1)} ms distributed ·{" "}
          {(job.SequentialNS / 1e6).toFixed(1)} ms sequential
        </div>
      )}
      {active(job) && <progress max={16} value={count} />}
    </section>
  );
}
