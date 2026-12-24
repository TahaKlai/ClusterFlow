import { useState } from "react";
import { Network, SlidersHorizontal, History } from "lucide-react";
import { api, clock, healthy, name, type Data } from "./api";
export const policies: Record<string, [string, string]> = {
  round_robin: [
    "Round Robin",
    "Rotate across eligible workers. Predictable for similar tasks, but ignores speed.",
  ],
  weighted: [
    "Weighted Round Robin",
    "Accumulate weight on each eligible turn. Prefer larger shares without exceeding physical slots. Busy workers miss turns.",
  ],
  least_loaded: [
    "Least Loaded",
    "Maximize free slots divided by capacity. Tracks congestion but cannot predict task cost.",
  ],
  resource: [
    "Resource-Aware",
    "Scale free slots by relative processing rate after three observations per workload. Cold workers use free slots. Sensitive to workload changes.",
  ],
  priority: [
    "Priority + aging",
    "Choose high-priority jobs first, adding one point per two seconds of waiting. Use least-loaded placement. Existing work is never preempted.",
  ],
};
export const title = (id: string) => policies[id]?.[0] ?? id;
export function Policies({ data }: { data: Data }) {
  const [message, set] = useState("");
  const mode = data.live?.Strategy ?? "round_robin";
  async function apply(params: string) {
    try {
      await api("strategy?" + params, "POST");
      set("Configuration applied to future assignments.");
    } catch (e) {
      set(String(e));
    }
  }
  const decisions = data.jobs
    .flatMap((j) => j.History.filter((e) => e.Decision))
    .sort((a, b) => Date.parse(b.At) - Date.parse(a.At))
    .slice(0, 30);
  return (
    <>
      <section className="panel">
        <h2>
          <Network />
          Placement policy <span className="pill ml-auto">{title(mode)}</span>
        </h2>
        <div className="choices">
          {Object.entries(policies).map(([key, [label, help]]) => (
            <button
              key={key}
              aria-pressed={mode === key}
              onClick={() => apply("mode=" + key)}
            >
              <strong>{label}</strong>
              <small>{help}</small>
            </button>
          ))}
        </div>
        {message && <p role="status">{message}</p>}
      </section>
      <section className="panel">
        <h2>
          <SlidersHorizontal />
          Worker limits
        </h2>
        <p>
          Capacity limits concurrent assignments. Weight sets the relative share
          of eligible turns. Edits last until this worker reconnects.
        </p>
        {data.workers.filter(healthy).map((w) => (
          <form
            className="slotrow"
            key={w.ID + w.Capacity + "-" + w.Weight}
            onSubmit={(e) => {
              e.preventDefault();
              const f = new FormData(e.currentTarget);
              apply(
                "mode=" +
                  mode +
                  "&worker=" +
                  encodeURIComponent(w.ID) +
                  "&capacity=" +
                  f.get("capacity") +
                  "&weight=" +
                  f.get("weight"),
              );
            }}
          >
            <strong>{name(w)}</strong>
            <span>{w.Tasks.length} active</span>
            <label>
              Capacity · max {w.MaxCapacity}
              <input
                name="capacity"
                type="number"
                min={Math.max(1, w.Tasks.length)}
                max={w.MaxCapacity}
                defaultValue={w.Capacity}
                required
              />
            </label>
            <label>
              Weight · 1–16
              <input
                name="weight"
                type="number"
                min={1}
                max={16}
                defaultValue={w.Weight}
                required
              />
            </label>
            <button className="secondary">Apply</button>
          </form>
        ))}
      </section>
      <section className="panel">
        <h2>
          <History />
          Latest assignments
        </h2>
        <div className="scroll">
          <table>
            <thead>
              <tr>
                {[
                  "Time",
                  "Task",
                  "Policy",
                  "Worker",
                  "Free",
                  "Priority",
                  "Score",
                  "Reason",
                ].map((x) => (
                  <th key={x}>{x}</th>
                ))}
              </tr>
            </thead>
            <tbody>
              {decisions.map((e) => {
                const d = e.Decision!;
                return (
                  <tr key={e.Task + "-" + e.Attempt}>
                    <td>{clock(e.At)}</td>
                    <td>#{e.Task}</td>
                    <td>{title(d.Strategy)}</td>
                    <td>{e.Worker.slice(0, 4)}</td>
                    <td>{d.Free}</td>
                    <td>{d.Priority}</td>
                    <td>{d.Score.toFixed(2)}</td>
                    <td>{d.Reason}</td>
                  </tr>
                );
              })}
            </tbody>
          </table>
        </div>
        {!decisions.length && (
          <p>Submit a task to inspect a scheduling decision.</p>
        )}
      </section>
    </>
  );
}
