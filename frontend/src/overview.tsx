import {
  Activity,
  ArrowRight,
  Check,
  CheckCircle2,
  Clock3,
  Layers,
  Server,
  TriangleAlert,
  Zap,
  Send,
  RotateCcw,
  BarChart3,
} from "lucide-react";
import {
  AreaChart,
  Area,
  ResponsiveContainer,
  XAxis,
  YAxis,
  CartesianGrid,
  Tooltip,
} from "recharts";
import { Link } from "react-router-dom";
import {
  type Data,
  type Job,
  type Worker,
  clock,
  ms,
  duration,
  label,
  name,
  healthy,
  short,
} from "./api";
import { Topology } from "./topology";
export function Feed({
  data,
  open,
}: {
  data: Data;
  open: (id: string) => void;
}) {
  return (
    <section className="panel feed">
      <h2>
        <Activity />
        Live activity
        <Link to="/history" className="ml-auto">
          View history <ArrowRight />
        </Link>
      </h2>
      {!data.events.length && <p>Waiting for cluster activity</p>}
      {data.events.slice(0, 5).map((e) => {
        const Icon =
          e.Event === "completed" || e.Event === "accepted"
            ? Check
            : e.Event.includes("expired") || e.Event.includes("disconnect")
              ? TriangleAlert
              : e.Attempt > 1
                ? RotateCcw
                : Send;
        return (
          <button
            className="event"
            key={e.Sequence}
            onClick={() => open(e.Job)}
          >
            <span
              className={
                "tile " +
                (Icon === Check
                  ? "green"
                  : Icon === TriangleAlert
                    ? "amber"
                    : "")
              }
            >
              <Icon />
            </span>
            <span>
              <strong>{label(e)}</strong>
              <small>
                {e.Task
                  ? "Task #" +
                    e.Task +
                    " · worker-" +
                    short(e.Worker).slice(0, 4).toLowerCase()
                  : "Job " + short(e.Job)}
              </small>
            </span>
            <time>{clock(e.At)}</time>
          </button>
        );
      })}
    </section>
  );
}
export function Overview({
  data,
  inspect,
  open,
}: {
  data: Data;
  inspect: (w: Worker) => void;
  open: (id: string) => void;
}) {
  const { jobs, live: m, workers } = data;
  if (!m) return <p>Synchronizing cluster…</p>;
  const t = m.Tasks,
    done = t.completed ?? 0,
    failed = (t.dead_letter ?? 0) + (t.timed_out ?? 0),
    ok = workers.filter(healthy),
    verified = jobs.filter((j) => j.Verified);
  const times = jobs.flatMap((j) =>
    j.History.filter((e) => e.Event === "accepted").map((e) => ms(e.At)),
  );
  const end = Math.floor(ms(m.At) / 1000);
  const series = Array.from({ length: 60 }, (_, i) => ({
    time: clock(new Date((end - 60 + i) * 1000).toISOString()),
    tasks: times.filter((x) => Math.floor(x / 1000) === end - 60 + i).length,
  }));
  const latency =
    verified.reduce((sum, j) => sum + duration(j), 0) / verified.length;
  const cards = [
    {
      title: "Active workers",
      value: ok.length,
      info:
        ok.length +
        " healthy · " +
        (workers.length - ok.length) +
        " unavailable",
      Icon: Server,
      color: "blue",
    },
    {
      title: "Completed tasks",
      value: done,
      info: (t.running ?? 0) + " running · " + (t.queued ?? 0) + " queued",
      Icon: Layers,
      color: "violet",
    },
    {
      title: "Throughput",
      value: series[59].tasks,
      info: "Last full second",
      Icon: Zap,
      color: "cyan",
      unit: "tasks/s",
    },
    {
      title: "Success rate",
      value: done + failed ? +((100 * done) / (done + failed)).toFixed(1) : "—",
      unit: done + failed ? "%" : "",
      info: failed + " failed · " + (t.canceled ?? 0) + " canceled",
      Icon: CheckCircle2,
      color: "green",
    },
  ];
  const total = Object.values(t).reduce((a, b) => a + b, 0);
  const util = ok.filter((w) => w.Busy).length;
  return (
    <>
      <div className="kpis">
        {cards.map((c) => (
          <section key={c.title} className="panel metric">
            <div className="flex items-center gap-3">
              <span className={"tile " + c.color}>
                <c.Icon />
              </span>
              {c.title}
            </div>
            <b>
              {c.value} <em>{c.unit}</em>
            </b>
            <small>{c.info}</small>
          </section>
        ))}
      </div>
      <div className="pair">
        <Topology data={data} inspect={inspect} />
        <Feed data={data} open={open} />
      </div>
      <div className="pair">
        <section className="panel chart">
          <h2>
            <Activity />
            Task throughput
            <small className="ml-auto">Last 60 seconds · tasks/s</small>
          </h2>
          <ResponsiveContainer width="100%" height={182}>
            <AreaChart
              data={series}
              margin={{ top: 16, right: 34, bottom: 8, left: -16 }}
            >
              <defs>
                <linearGradient id="area" x1="0" y1="0" x2="0" y2="1">
                  <stop stopColor="#408bff" stopOpacity=".48" />
                  <stop offset="1" stopColor="#408bff" stopOpacity=".01" />
                </linearGradient>
              </defs>
              <CartesianGrid
                stroke="var(--line)"
                vertical={false}
                strokeDasharray="3 4"
              />
              <XAxis
                dataKey="time"
                tickLine={false}
                axisLine={false}
                minTickGap={32}
              />
              <YAxis
                allowDecimals={false}
                domain={[0, (v: number) => Math.max(1, v)]}
                axisLine={false}
                tickLine={false}
              />
              <Tooltip
                contentStyle={{
                  background: "var(--surface)",
                  borderColor: "var(--line)",
                }}
              />
              <Area
                type="linear"
                isAnimationActive={false}
                dataKey="tasks"
                stroke="#438aff"
                strokeWidth={2}
                fill="url(#area)"
              />
            </AreaChart>
          </ResponsiveContainer>
        </section>
        <section className="panel">
          <h2>
            <BarChart3 />
            Task distribution<small className="ml-auto">{total} tasks</small>
          </h2>
          <div className="pad">
            <div className="bar">
              {Object.entries(t).map(([k, v]) => (
                <i key={k} className={k} style={{ flex: v }} />
              ))}
            </div>
            <div className="legend">
              {Object.entries(t).map(([k, v]) => (
                <span key={k}>
                  <i className={k} />
                  {k.replace("_", " ")} · {v}
                </span>
              ))}
              {!total && "No tasks yet"}
            </div>
            <div className="flex justify-between">
              Worker utilization{" "}
              <strong>
                {util} / {ok.length} slots
              </strong>
            </div>
            <div className="bar">
              <i style={{ width: (util / ok.length) * 100 + "%" }} />
            </div>
          </div>
        </section>
      </div>
      <div className="pair">
        <section className="panel">
          <h2>
            <Clock3 />
            Recent executions
          </h2>
          {jobs.slice(0, 5).map((j: Job) => (
            <button className="line" key={j.ID} onClick={() => open(j.ID)}>
              {short(j.ID)}
              <span>Σ squares · {j.N.toLocaleString()}</span>
              <span className={"pill " + j.State}>{j.State}</span>
            </button>
          ))}
          {!jobs.length && <p>No jobs submitted</p>}
        </section>
        <section className="panel">
          <h2>
            <Server />
            Cluster details
          </h2>
          <div className="line">
            Coordinator uptime{" "}
            <strong>{Math.floor((ms(m.At) - ms(m.Started)) / 1000)} s</strong>
          </div>
          <div className="line">
            Mean verified job latency{" "}
            <strong>
              {verified.length ? latency.toFixed(1) + " ms" : "—"}
            </strong>
          </div>
          <div className="line">
            Reassignments{" "}
            <strong>
              {
                jobs
                  .flatMap((j) => j.History)
                  .filter(
                    (e) => e.Attempt > 1 && e.Event === "assigned_round_robin",
                  ).length
              }
            </strong>
          </div>
          {ok.map((w) => (
            <button key={w.ID} className="line" onClick={() => inspect(w)}>
              {name(w)}
              <span>
                {
                  jobs
                    .flatMap((j) => j.Parts)
                    .filter((p) => p.Worker === w.ID && p.State === "completed")
                    .length
                }{" "}
                completed
              </span>
            </button>
          ))}
        </section>
      </div>
    </>
  );
}
