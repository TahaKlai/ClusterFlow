import { useState } from "react";
import { useQuery } from "@tanstack/react-query";
import {
  Activity,
  ChevronRight,
  Clock3,
  FlaskConical,
  Play,
  ShieldAlert,
  ListChecks,
  CheckCircle2,
} from "lucide-react";
import {
  active,
  api,
  clock,
  duration,
  healthy,
  label,
  ms,
  name,
  short,
  type Data,
  type Job,
  type Worker,
} from "./api";
import { Topology } from "./topology";
type Open = (id: string) => void;
type Inspect = (w: Worker) => void;
export function Form({ open }: { open: Open }) {
  const [error, set] = useState(""),
    [busy, wait] = useState(false);
  return (
    <section className="panel">
      <h2>
        <FlaskConical />
        Workload configuration
      </h2>
      <form
        onSubmit={async (e) => {
          e.preventDefault();
          const f = new FormData(e.currentTarget);
          wait(true);
          set("");
          try {
            const j = await api<{ ID: string }>(
              "jobs?n=" + f.get("n") + "&parts=" + f.get("parts"),
              "POST",
            );
            open(j.ID);
          } catch (e) {
            set(String(e));
          } finally {
            wait(false);
          }
        }}
      >
        <label>
          Workload
          <select>
            <option>Sum of squares</option>
          </select>
        </label>
        <label>
          Upper bound · 1 – 2,000,000
          <input
            required
            type="number"
            name="n"
            min="1"
            max="2000000"
            defaultValue="2000000"
          />
        </label>
        <label>
          Partitions · 1 – 32
          <input
            required
            type="number"
            name="parts"
            min="1"
            max="32"
            defaultValue="3"
          />
        </label>
        <p>
          Each worker sums i² over a disjoint range. The coordinator adds the
          partial sums and verifies the result against n(n + 1)(2n + 1) / 6.
          Partitions cannot exceed n.
        </p>
        {error && <p role="alert">{error}</p>}
        <button disabled={busy} className="primary">
          <Play />
          Run workload
        </button>
      </form>
    </section>
  );
}
export function Timeline({ j }: { j: Job }) {
  return (
    <section className="panel">
      <h2>
        <Activity />
        Execution timeline
      </h2>
      <ol>
        {j.History.map((e, i) => (
          <li key={i} className={e.Event}>
            <span>
              <strong>{label(e)}</strong>
              <small>
                {e.Worker
                  ? "worker-" +
                    e.Worker.slice(0, 4).toLowerCase() +
                    " · task #" +
                    e.Task +
                    " · attempt " +
                    e.Attempt
                  : short(j.ID)}
              </small>
            </span>
            <time>+{ms(e.At) - ms(j.Created)} ms</time>
          </li>
        ))}
      </ol>
    </section>
  );
}
export function JobDetail({ id, data }: { id: string; data: Data }) {
  const [err, set] = useState("");
  const recent = data.jobs.find((j) => j.ID === id);
  const q = useQuery({
    queryKey: ["history", id],
    queryFn: () => api<Job[]>("history?id=" + id),
    enabled: !recent,
  });
  const j = recent ?? q.data?.[0];
  if (!j)
    return (
      <p>{q.isLoading ? "Loading execution…" : "Execution unavailable"}</p>
    );
  return (
    <>
      <h3>Job {j.ID}</h3>
      <div className="line">
        <span className={"pill " + j.State}>{j.State}</span>
        {active(j) ? (
          <button
            className="danger"
            onClick={() =>
              api("jobs/" + id, "DELETE").catch((e) => set(String(e)))
            }
          >
            Cancel job
          </button>
        ) : (
          duration(j) + " ms"
        )}
      </div>
      {err && <p role="alert">{err}</p>}
      <p>
        Σ squares through {j.N.toLocaleString()} · {j.Parts.length} partitions
      </p>
      {j.Verified && (
        <div className="result">
          <CheckCircle2 />
          Verified sum <b>{j.SumDecimal}</b>
        </div>
      )}
      {j.Parts.map((p) => (
        <div className="line" key={p.Task}>
          #{p.Task} · {p.First}–{p.Last}
          <span>
            {short(p.Worker) || "Unassigned"} · {p.State}
          </span>
        </div>
      ))}
      <Timeline j={j} />
    </>
  );
}
export function JobTable({
  data,
  open,
  history = false,
}: {
  data: Data;
  open: Open;
  history?: boolean;
}) {
  const [search, find] = useState(""),
    [state, filter] = useState(""),
    [page, move] = useState(0),
    [order, sort] = useState("Newest");
  const q = useQuery({
    queryKey: ["history", page, state],
    queryFn: () =>
      api<Job[]>("history?offset=" + page * 25 + "&state=" + state),
    enabled: history,
  });
  const all = history ? (q.data ?? []) : data.jobs;
  const list = all.filter(
    (j) =>
      (!state || j.State === state) &&
      [j.ID, ...j.Parts.flatMap((p) => [p.Task, p.Worker])]
        .join(" ")
        .toLowerCase()
        .includes(search.toLowerCase()),
  );
  if (order === "Oldest") list.reverse();
  if (order === "Largest") list.sort((a, b) => b.N - a.N);
  const rows = history ? list : list.slice(page * 10, page * 10 + 10);
  return (
    <section className="panel">
      <h2>
        <ListChecks />
        {history ? "Persistent job history" : "Recent jobs"}
        <small className="ml-auto">
          {history ? "SQLite · 25 per page" : "Active + recent"}
        </small>
      </h2>
      <div className="tools">
        <input
          aria-label="Search jobs"
          placeholder={
            history ? "Search this page" : "Search job, task or worker"
          }
          value={search}
          onChange={(e) => {
            find(e.target.value);
            if (!history) move(0);
          }}
        />
        <select
          aria-label="Filter status"
          value={state}
          onChange={(e) => {
            filter(e.target.value);
            move(0);
          }}
        >
          <option value="">All statuses</option>
          {[
            "queued",
            "running",
            "completed",
            "timed_out",
            "canceled",
            "dead_letter",
          ].map((s) => (
            <option key={s}>{s}</option>
          ))}
        </select>
        <select
          aria-label="Sort jobs"
          value={order}
          onChange={(e) => sort(e.target.value)}
        >
          <option>Newest</option>
          <option>Oldest</option>
          <option>Largest</option>
        </select>
      </div>
      <div className="scroll">
        <table>
          <thead>
            <tr>
              {[
                "Job ID",
                "Workload",
                "Tasks",
                "Status",
                "Submitted",
                "Latency",
                "",
              ].map((x) => (
                <th key={x}>{x}</th>
              ))}
            </tr>
          </thead>
          <tbody>
            {rows.map((j) => (
              <tr key={j.ID} onClick={() => open(j.ID)}>
                <td>
                  <button>{short(j.ID)}</button>
                </td>
                <td>Σ squares · {j.N.toLocaleString()}</td>
                <td>
                  {j.Parts.filter((p) => p.State === "completed").length}/
                  {j.Parts.length}
                </td>
                <td>
                  <span className={"pill " + j.State}>
                    {j.State.replace("_", " ")}
                  </span>
                </td>
                <td>
                  {new Date(j.Created).toLocaleDateString()} ·{" "}
                  {clock(j.Created)}
                </td>
                <td>{active(j) ? "—" : duration(j) + " ms"}</td>
                <td>
                  <ChevronRight />
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
      {!rows.length && (
        <p>
          {q.isLoading
            ? "Loading…"
            : q.error
              ? "History unavailable"
              : "No matching jobs"}
        </p>
      )}
      <div className="tools">
        <button
          className="secondary"
          disabled={!page}
          onClick={() => move(page - 1)}
        >
          Previous
        </button>
        Page {page + 1}
        <button
          className="secondary"
          disabled={history ? all.length < 25 : list.length <= (page + 1) * 10}
          onClick={() => move(page + 1)}
        >
          Next
        </button>
      </div>
    </section>
  );
}
export function WorkerDetail({
  w,
  data,
  open,
}: {
  w: Worker;
  data: Data;
  open: Open;
}) {
  const events = data.jobs.flatMap((j) =>
    j.History.filter((e) => e.Worker === w.ID).map((e) => ({ ...e, id: j.ID })),
  );
  const success = events.filter((e) => e.Event === "accepted");
  const latencies = success.map(
    (e) =>
      ms(e.At) -
      ms(
        events.find(
          (a) =>
            a.Task === e.Task &&
            a.Attempt === e.Attempt &&
            a.Event === "assigned_round_robin",
        )!.At,
      ),
  );
  return (
    <>
      <h3>{name(w)}</h3>
      <p>{w.ID}</p>
      {Object.entries({
        Health: w.State,
        "Free slots": healthy(w) && !w.Busy ? 1 : 0,
        "Current task": w.Busy ? "#" + w.Task : "—",
        Registered: new Date(w.Registered).toLocaleString(),
        "Last heartbeat": clock(w.LastSeen),
        "Accepted tasks": success.length,
        "Failed attempts": events.filter((e) =>
          ["lease_expired", "heartbeat_expired", "invalid_result"].includes(
            e.Event,
          ),
        ).length,
        "Mean assignment latency": latencies.length
          ? (latencies.reduce((a, b) => a + b) / latencies.length).toFixed(1) +
            " ms"
          : "—",
      }).map(([k, v]) => (
        <div className="line" key={k}>
          <span>{k}</span>
          <strong>{v}</strong>
        </div>
      ))}
      <h2>
        <Clock3 />
        Recent assignments
      </h2>
      {data.jobs
        .filter((j) => j.History.some((e) => e.Worker === w.ID))
        .map((j) => (
          <button className="line" key={j.ID} onClick={() => open(j.ID)}>
            {short(j.ID)}
            <span>
              {clock(j.Created)} · {j.State}
            </span>
          </button>
        ))}
    </>
  );
}
export function Workers({ data, inspect }: { data: Data; inspect: Inspect }) {
  const [query, set] = useState(""),
    [state, filter] = useState(""),
    [order, sort] = useState("Name");
  const list = data.workers
    .filter(
      (w) =>
        (!state || state === w.State) &&
        (w.ID + name(w)).toLowerCase().includes(query.toLowerCase()),
    )
    .sort((a, b) =>
      order === "Name"
        ? a.ID.localeCompare(b.ID)
        : ms(b.LastSeen) - ms(a.LastSeen),
    );
  return (
    <>
      <div className="tools">
        <input
          aria-label="Worker search"
          placeholder="Search workers"
          onChange={(e) => set(e.target.value)}
        />
        <select
          aria-label="Worker status"
          onChange={(e) => filter(e.target.value)}
        >
          <option value="">All states</option>
          {["idle", "running", "suspect", "offline"].map((x) => (
            <option key={x}>{x}</option>
          ))}
        </select>
        <select
          aria-label="Worker order"
          onChange={(e) => sort(e.target.value)}
        >
          <option>Name</option>
          <option>Last heartbeat</option>
        </select>
      </div>
      <div className="workers">
        {list.map((w) => (
          <button className="panel" key={w.ID} onClick={() => inspect(w)}>
            <h2>
              <i
                className={
                  "dot " + (!healthy(w) ? "bad" : w.Busy ? "blue" : "")
                }
              />
              {name(w)}
              <small className="ml-auto">{w.State}</small>
            </h2>
            <div className="line">
              Active assignment{" "}
              <strong>{w.Busy ? "#" + w.Task : "None"}</strong>
            </div>
            <div className="line">
              Slots in use{" "}
              <strong>
                {w.Busy ? 1 : 0}/{w.Capacity}
              </strong>
            </div>
            <div className="line">
              Heartbeat <strong>{clock(w.LastSeen)}</strong>
            </div>
            <div className="line">
              Inspect worker
              <ChevronRight />
            </div>
          </button>
        ))}
      </div>
      {!list.length && <p>No matching workers</p>}
    </>
  );
}
export function Recovery({
  data,
  inspect,
  open,
}: {
  data: Data;
  inspect: Inspect;
  open: Open;
}) {
  const j = data.jobs.find((x) => x.Demonstration);
  const [err, set] = useState(""),
    [pending, wait] = useState(false);
  const enough = data.workers.filter((w) => w.State === "idle").length >= 2;
  const time = (k: string) => j?.History.find((e) => e.Event === k)?.At;
  const start = time("injected_disconnect"),
    expired = time("heartbeat_expired"),
    retry = j?.History.find(
      (e) => e.Event === "assigned_round_robin" && e.Attempt === 2,
    )?.At;
  const diff = (a?: string, b?: string) =>
    a && b ? ms(b) - ms(a) + " ms" : "—";
  async function send(path: string) {
    set("");
    wait(true);
    try {
      await api(path, "POST");
    } catch (e) {
      set(String(e));
    } finally {
      wait(false);
    }
  }
  return (
    <>
      <section className="panel">
        <h2>
          <ShieldAlert />
          Controlled failure injection
        </h2>
        <div className="pad">
          <p>
            Start a verified sum of squares on two or more idle workers. The
            first worker holds its result for 20 seconds. Confirm an
            interruption during this window to disconnect its gRPC stream and
            observe recovery.
          </p>
          {j && active(j) ? (
            <div className="tools">
              {!start && j.Parts[0].Attempt === 1 && (
                <button
                  className="danger"
                  disabled={pending || !j.Parts[0].Started}
                  onClick={() => {
                    if (
                      confirm(
                        "Interrupt the assigned demonstration worker connection? Its computation will be retried.",
                      )
                    )
                      send("demonstrations/" + j.ID + "/interrupt");
                  }}
                >
                  Interrupt worker
                </button>
              )}
              <button className="secondary" onClick={() => open(j.ID)}>
                Inspect active job
              </button>
            </div>
          ) : (
            <button
              className="primary"
              disabled={!enough || pending || data.jobs.some(active)}
              onClick={() => send("demonstrations")}
            >
              <Play />
              Start demonstration
            </button>
          )}
          {err && <p role="alert">{err}</p>}
          {!enough && !j && <p>Waiting for two idle workers</p>}
        </div>
      </section>
      {j && (
        <div className="kpis">
          {Object.entries({
            Detection: diff(start, expired),
            "Reassignment after expiry": diff(expired, retry),
            "Total recovery": diff(start, time("completed")),
            "Attempts / accepted":
              j.Parts[0].Attempt +
              " / " +
              j.History.filter((e) => e.Event === "accepted").length,
          }).map(([k, v]) => (
            <div key={k} className="panel pad">
              {k}
              <h3>{v}</h3>
            </div>
          ))}
        </div>
      )}
      <div className="pair">
        <div className="stack">
          <Topology data={data} inspect={inspect} />
          {j?.Verified && (
            <button className="result" onClick={() => open(j.ID)}>
              <CheckCircle2 />
              Verified sum <b>{j.SumDecimal}</b>
            </button>
          )}
        </div>
        {j ? (
          <Timeline j={j} />
        ) : (
          <p>Start a demonstration to record its timeline.</p>
        )}
      </div>
    </>
  );
}
