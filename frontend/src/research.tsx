import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { BarChart3, Download, Play, FlaskConical } from "lucide-react";
import {
  BarChart,
  Bar,
  CartesianGrid,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
  LineChart,
  Line,
  Legend,
} from "recharts";
import { api } from "./api";
import { policies, title } from "./policies";
type Config = {
  Scenario: string;
  Workers: number;
  Profile: string;
  Mode: string;
  Reps: number;
};
type Row = Config & {
  Run: number;
  TotalMS: number;
  JobsSec: number;
  MeanMS: number;
  P50: number;
  P95: number;
  QueueMS: number;
  PickUS: number;
  Speedup: number;
  Efficiency: number;
  Fairness: number;
  Utilization: number;
  RecoveryMS: number;
  DetectionMS: number;
  HighMS: number;
  Counts: number[] | null;
  Busy: number[] | null;
  Latencies: number[];
};
type Study = {
  Started: string;
  Config: Config;
  State: string;
  Rows: Row[];
  Total: number;
};
const colors = [
  "#5d9aff",
  "#25cea7",
  "#b094ff",
  "#f8b74d",
  "#ff7e95",
  "#20c3e2",
];
const scenarios: Record<string, string> = {
  small: "Small · Monte Carlo",
  large: "Large · matrices",
  mixed: "Mixed kernels",
  uneven: "Uneven matrices",
  failure: "Controlled stream loss",
  priority: "Priority comparison",
  pi: "Monte Carlo π",
  integrate: "Integration",
  sort: "Parallel sorting",
  matrix: "Matrix multiplication",
  mandelbrot: "Mandelbrot",
  squares: "Sum of squares",
};
function save(rows: Row[], csv: boolean) {
  const cols = Object.keys(rows[0]) as (keyof Row)[];
  const body = csv
    ? [
        cols.join(","),
        ...rows.map((row) =>
          cols
            .map((k) => JSON.stringify(row[k])?.replaceAll(",", ";"))
            .join(","),
        ),
      ].join("\n")
    : JSON.stringify(rows);
  const a = document.createElement("a");
  a.href = URL.createObjectURL(
    new Blob([body], { type: csv ? "text/csv" : "application/json" }),
  );
  a.download = "clusterflow." + (csv ? "csv" : "json");
  a.click();
  setTimeout(() => URL.revokeObjectURL(a.href), 500);
}
const avg = (values: number[]) =>
  values.reduce((a, b) => a + b, 0) / values.length;
const median = (xs: number[]) => {
  const a = [...xs].sort((a, b) => a - b);
  return (a[Math.floor(a.length / 2)] + a[Math.floor((a.length - 1) / 2)]) / 2;
};
const tip = {
  background: "var(--surface)",
  border: "1px solid var(--line)",
  borderRadius: 8,
};
const abbreviate = (m: string) =>
  ({
    sequential: "Seq",
    round_robin: "RR",
    weighted: "WRR",
    least_loaded: "Least",
    resource: "Resource",
    priority: "Aging",
  })[m] ?? m;
function Results({ rows, related }: { rows: Row[]; related: Row[] }) {
  if (!rows.length)
    return (
      <section className="panel">
        <p>
          No measured runs yet. Start a study or open the published dataset.
        </p>
      </section>
    );
  const modes = [...new Set(rows.map((r) => r.Mode))];
  const summary = modes.map((m) => {
    const subset = rows.filter((r) => r.Mode === m);
    const med = (key: keyof Row) => median(subset.map((r) => Number(r[key])));
    const lat = subset.flatMap((r) => r.Latencies).sort((a, b) => a - b);
    const quant = (p: number) => lat[Math.ceil(p * lat.length) - 1];
    return {
      mode: m,
      label: abbreviate(m),
      runs: subset.length,
      jobs: med("JobsSec"),
      time: med("TotalMS"),
      p50: quant(0.5),
      p95: quant(0.95),
      p99: lat.length >= 100 ? quant(0.99) : null,
      mean: avg(lat),
      speed: med("Speedup"),
      eff: 100 * med("Efficiency"),
      fair: med("Fairness"),
      queue: med("QueueMS"),
      pick: med("PickUS"),
      detection: med("DetectionMS"),
      recovery: med("RecoveryMS"),
      high: med("HighMS"),
      util: 100 * med("Utilization"),
      busy: (subset[0].Busy ?? []).map((_, i) =>
        avg(subset.map((r) => r.Busy![i])),
      ),
      counts: (subset[0].Counts ?? []).map((_, i) =>
        avg(subset.map((r) => r.Counts![i])),
      ),
    };
  });
  const pooled = modes.map((m) =>
    rows
      .filter((r) => r.Mode === m)
      .flatMap((r) => r.Latencies)
      .sort((a, b) => a - b),
  );
  const distribution = Array.from(
    { length: pooled.every((x) => x.length >= 100) ? 100 : 95 },
    (_, i) => ({
      rank: i + 1,
      ...Object.fromEntries(
        modes.map((m, j) => [
          m,
          pooled[j][Math.ceil(((i + 1) * pooled[j].length) / 100) - 1],
        ]),
      ),
    }),
  );
  const failure = rows[0].Scenario === "failure";
  const curves = (metric: "Speedup" | "Efficiency") =>
    [...new Set(related.map((r) => r.Workers))]
      .sort((a, b) => a - b)
      .map((n) => ({
        n,
        ...Object.fromEntries(
          modes.map((m) => [
            m,
            median(
              related
                .filter((r) => r.Workers === n && r.Mode === m)
                .map((r) => r[metric]),
            ),
          ]),
        ),
      }));
  return (
    <>
      <section className="panel">
        <h2>
          <BarChart3 />
          Measured runs{" "}
          <div className="ml-auto flex gap-2">
            {["CSV", "JSON"].map((x) => (
              <button
                className="secondary"
                key={x}
                onClick={() => save(rows, x === "CSV")}
              >
                <Download />
                {x}
              </button>
            ))}
          </div>
        </h2>
        <div className="scroll">
          <table>
            <thead>
              <tr>
                {[
                  "Strategy",
                  "Runs",
                  "Jobs/s",
                  "Time ms",
                  "Speedup",
                  "Efficiency",
                  "Jain",
                  "Mean ms",
                  "P50",
                  "P95",
                  "P99",
                  "Queue ms",
                  "Pick µs",
                  "Urgent ms",
                ].map((x) => (
                  <th key={x}>{x}</th>
                ))}
              </tr>
            </thead>
            <tbody>
              {summary.map((s) => (
                <tr key={s.mode}>
                  <td>
                    {s.mode === "sequential" ? "Sequential" : title(s.mode)}
                  </td>
                  <td>{s.runs}</td>
                  {[
                    s.jobs,
                    s.time,
                    s.speed,
                    s.eff,
                    s.fair,
                    s.mean,
                    s.p50,
                    s.p95,
                    s.p99,
                    s.queue,
                    s.pick,
                    s.high,
                  ].map((v, i) => (
                    <td key={i}>
                      {v === null ||
                      (s.mode === "sequential" && [4, 9, 10].includes(i)) ||
                      (i === 11 && !v)
                        ? "—"
                        : v.toFixed(i === 4 ? 3 : 2) + (i === 3 ? "%" : "")}
                    </td>
                  ))}
                </tr>
              ))}
            </tbody>
          </table>
        </div>
        <p>
          Median across runs · latency pooled across 24 jobs per run · P99
          requires 100 jobs. Sequential rows exclude transport. Pick time covers
          worker selection only.
        </p>
      </section>
      <div className="duo">
        {[
          ["Throughput · jobs/s", "jobs"],
          ["Elapsed time · ms", "time"],
          ["Job latency · ms", "p50", "p95", "p99"],
          ...(failure
            ? [["Controlled loss · ms", "detection", "recovery"]]
            : [["Reserved slots · %", "util"]]),
        ].map(([heading, ...keys]) => (
          <section className="panel chart" key={heading}>
            <h2>{heading}</h2>
            <ResponsiveContainer height={215} width="100%">
              <BarChart
                data={
                  ["util", "detection"].includes(keys[0])
                    ? summary.filter((s) => s.mode !== "sequential")
                    : summary
                }
                margin={{ top: 20, right: 12 }}
              >
                <CartesianGrid vertical={false} stroke="var(--line)" />
                <XAxis dataKey="label" />
                <YAxis width={53} />
                <Tooltip contentStyle={tip} cursor={{ fill: "var(--hover)" }} />
                {keys.map((k, i) => (
                  <Bar
                    key={k}
                    dataKey={k}
                    fill={colors[i]}
                    radius={[5, 5, 0, 0]}
                    maxBarSize={54}
                  />
                ))}
                {keys.length > 1 && <Legend />}
              </BarChart>
            </ResponsiveContainer>
          </section>
        ))}
      </div>
      <section className="panel chart">
        <h2>Latency distribution · ms by percentile</h2>
        <ResponsiveContainer width="100%" height={228}>
          <LineChart data={distribution} margin={{ top: 12, right: 24 }}>
            <CartesianGrid stroke="var(--line)" />
            <XAxis dataKey="rank" tickFormatter={(x) => "P" + x} />
            <YAxis />
            <Tooltip contentStyle={tip} />
            <Legend />
            {modes.map((m, i) => (
              <Line
                dataKey={m}
                name={abbreviate(m)}
                key={m}
                stroke={colors[i]}
                strokeWidth={2}
                dot={false}
                isAnimationActive={false}
              />
            ))}
          </LineChart>
        </ResponsiveContainer>
      </section>
      <section className="panel">
        <h2>Worker utilization and distribution</h2>
        {summary
          .filter((s) => s.busy.length)
          .map((s) => (
            <div className="heat" key={s.mode}>
              <b>{s.label}</b>
              {s.busy.map((v, i) => (
                <span
                  key={i}
                  style={{
                    background: "rgba(28,145,208," + (0.08 + 0.55 * v) + ")",
                  }}
                >
                  W{i + 1} · {(100 * v).toFixed()}%
                  <small>{s.counts[i].toFixed(1)} tasks</small>
                </span>
              ))}
            </div>
          ))}
        <p>
          Mean occupied slot time and accepted tasks per run, in registration
          order. A reserved slot includes time awaiting results or failure
          detection.
        </p>
      </section>
      <div className="duo">
        {(["Speedup", "Efficiency"] as const).map((key) => (
          <section className="panel chart" key={key}>
            <h2>{key} by worker count</h2>
            <ResponsiveContainer width="100%" height={240}>
              <LineChart data={curves(key)} margin={{ top: 20, right: 24 }}>
                <CartesianGrid stroke="var(--line)" />
                <XAxis dataKey="n" />
                <YAxis />
                <Tooltip contentStyle={tip} />
                <Legend />
                {modes.map((m, i) => (
                  <Line
                    dataKey={m}
                    name={abbreviate(m)}
                    key={m}
                    stroke={colors[i]}
                    strokeWidth={2}
                    dot={{ r: 4 }}
                  />
                ))}
              </LineChart>
            </ResponsiveContainer>
          </section>
        ))}
      </div>
    </>
  );
}
export function Research() {
  const [pick, choose] = useState("published"),
    [scenario, scenarioSet] = useState("large"),
    [profile, profileSet] = useState("varied"),
    [workers, workerSet] = useState(4),
    [error, set] = useState("");
  const q = useQuery({
    queryKey: ["studies"],
    queryFn: () => api<{ Current: Study | null; History: Study[] }>("studies"),
    refetchInterval: (q) =>
      q.state.data?.Current?.State === "running" ? 700 : false,
  });
  const archive = useQuery({
    queryKey: ["archive"],
    queryFn: () => api<Row[]>("study-data"),
    staleTime: Infinity,
  });
  const current = q.data?.Current;
  const running = current?.State === "running";
  const past = q.data?.History ?? [];
  const selection =
    pick === "current" ? current : past.find((x) => x.Started === pick);
  const related =
    pick === "published"
      ? (archive.data ?? []).filter(
          (r) => r.Scenario === scenario && r.Profile === profile,
        )
      : (selection?.Rows ?? []);
  const rows =
    pick === "published"
      ? related.filter((r) => r.Workers === workers)
      : related;
  async function request(path: string, method: string) {
    try {
      set("");
      await api(path, method);
      choose("current");
      await q.refetch();
    } catch (e) {
      set(String(e));
    }
  }
  return (
    <>
      <section className="panel">
        <h2>
          <FlaskConical />
          Isolated experiment
        </h2>
        <form
          className="experiment"
          onSubmit={(e) => {
            e.preventDefault();
            const f = new FormData(e.currentTarget);
            request(
              "studies?" +
                new URLSearchParams([...f].map(([k, v]) => [k, String(v)])),
              "POST",
            );
          }}
        >
          <label>
            Workload
            <select
              name="scenario"
              value={scenario}
              onChange={(e) => scenarioSet(e.target.value)}
            >
              {Object.entries(scenarios).map(([id, name]) => (
                <option key={id} value={id}>
                  {name}
                </option>
              ))}
            </select>
          </label>
          <label>
            Strategy
            <select name="mode">
              <option value="all">Compare policies</option>
              {Object.keys(policies).map((m) => (
                <option key={m} value={m}>
                  {title(m)}
                </option>
              ))}
            </select>
          </label>
          <label>
            Worker profile
            <select
              name="profile"
              value={profile}
              onChange={(e) => profileSet(e.target.value)}
            >
              <option value="equal">Equal slots</option>
              <option value="varied">Varied slots</option>
            </select>
          </label>
          <label>
            Workers
            <select
              name="workers"
              value={workers}
              onChange={(e) => workerSet(+e.target.value)}
            >
              {[1, 2, 4, 8].map((n) => (
                <option key={n}>{n}</option>
              ))}
            </select>
          </label>
          <label>
            Repetitions
            <input
              name="reps"
              type="number"
              min="2"
              max="8"
              defaultValue="5"
              required
            />
          </label>
          {running ? (
            <button
              type="button"
              className="danger"
              onClick={() => request("studies", "DELETE")}
            >
              Cancel experiment
            </button>
          ) : (
            <button className="primary">
              <Play />
              Run study
            </button>
          )}
        </form>
        <p>
          One warm-up per strategy, 24 jobs per batch, seeds 42–65. Runs use a
          temporary loopback coordinator with independent workers and no SQLite
          writes in the timed path. Controlled loss disconnects a study worker
          only.
        </p>
        {current && (
          <div className="tools">
            {current.State} · {current.Rows.length}/{current.Total} measured
            runs <progress value={current.Rows.length} max={current.Total} />
          </div>
        )}
        {(error || q.error || archive.error) && (
          <p role="alert">
            {error || q.error?.message || archive.error?.message}
          </p>
        )}
      </section>
      <div className="tools">
        Results
        <select
          aria-label="Results source"
          value={pick}
          onChange={(e) => choose(e.target.value)}
        >
          <option value="published">Published study · local processes</option>
          {current && <option value="current">Latest experiment</option>}
          {past.map((x) => (
            <option key={x.Started} value={x.Started}>
              {new Date(x.Started).toLocaleString()} · {x.Config.Scenario} ·{" "}
              {x.State}
            </option>
          ))}
        </select>
        {selection
          ? selection.Config.Workers +
            " workers · " +
            selection.Config.Profile +
            " · " +
            selection.Config.Scenario
          : "Filtered by workload, profile and worker count above"}
      </div>
      <Results rows={rows} related={related} />
    </>
  );
}
