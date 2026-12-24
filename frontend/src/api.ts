import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useEffect, useState } from "react";
export type Worker = {
  ID: string;
  PID: number;
  State: string;
  Task: number;
  LastSeen: string;
  Registered: string;
  Capacity: number;
  MaxCapacity: number;
  Weight: number;
  Tasks: number[];
  Busy: boolean;
};
export type Log = {
  At: string;
  Task: number;
  Attempt: number;
  Worker: string;
  Event: string;
  Decision?: {
    Strategy: string;
    Free: number;
    Score: number;
    Reason: string;
    Priority: number;
    OverheadNS: number;
  };
};
export type Part = {
  Task: number;
  First: number;
  Data?: string;
  Last: number;
  Worker: string;
  Attempt: number;
  Started: boolean;
  State: string;
};
export type Job = {
  ID: string;
  State: string;
  Created: string;
  Deadline: string;
  History: Log[];
  N: number;
  Kind: string;
  Priority: number;
  Visual: boolean;
  Iterations: number;
  SequentialNS: number;
  DistributedNS: number;
  Result: string;
  Parts: Part[];
  Verified: boolean;
  SumDecimal: string;
  Demonstration: boolean;
};
export type Activity = Log & { Job: string; Sequence: number };
export type Metrics = {
  At: string;
  Started: string;
  Strategy: string;
  Throughput: number[];
  Sequence: number;
  Rejected: number;
  Tasks: Record<string, number>;
  Workers: Worker[];
  Events: Activity[] | null;
};
export const ms = (date: string) => Date.parse(date);
export const clock = (date: string) =>
  new Date(date).toLocaleTimeString("en-GB");
export const short = (id: string) => id?.slice(0, 7);
export const active = (j: Job) =>
  ["queued", "running", "backoff"].includes(j.State);
export function duration(j: Job) {
  return ms(j.History.at(-1)!.At) - ms(j.Created);
}
export async function api<T>(
  url: string,
  method = "GET",
  code?: string,
): Promise<T> {
  const r = await fetch("/" + url, {
    method,
    headers: code ? { "X-Pair": code } : { "X-ClusterFlow": "dashboard" },
    signal: AbortSignal.timeout(7000),
  });
  if (!r.ok)
    throw Error(
      r.status === 401
        ? "Pairing required"
        : r.status === 429
          ? "Rate limit reached. Try again shortly."
          : (await r.text()).trim() || "Request failed",
    );
  return r.status === 204 ? (undefined as T) : r.json();
}
export function useCluster() {
  const cache = useQueryClient();
  const [live, set] = useState<Metrics>();
  const [status, state] = useState("Connecting");
  const [events, feed] = useState<Activity[]>([]);
  const [gone, offline] = useState<Worker[]>([]);
  const q = useQuery({
    queryKey: ["jobs"],
    queryFn: () => api<{ Jobs: Job[] | null }>("jobs"),
    retry: false,
    refetchOnWindowFocus: false,
  });
  useEffect(() => {
    let stopped = false,
      socket: WebSocket,
      timer: number,
      delay = 500,
      old: Metrics | undefined;
    function open() {
      socket = new WebSocket(
        (location.protocol === "https:" ? "wss://" : "ws://") +
          location.host +
          "/events",
      );
      let first = true;
      socket.onmessage = (e) => {
        const m = JSON.parse(e.data) as Metrics;
        if (stopped) return;
        const prev = old;
        if (prev && m.Started === prev.Started && m.Sequence < prev.Sequence)
          return;
        if (first || prev?.Sequence !== m.Sequence) {
          cache.invalidateQueries({ queryKey: ["jobs"] });
          cache.invalidateQueries({ queryKey: ["history"] });
          feed((list) =>
            first
              ? [...(m.Events ?? [])].reverse()
              : [
                  ...(m.Events ?? [])
                    .filter((x) => x.Sequence > (prev?.Sequence ?? 0))
                    .reverse(),
                  ...list,
                ].slice(0, 128),
          );
        }
        if (
          first ||
          prev?.Workers.map((w) => w.ID).join() !==
            m.Workers.map((w) => w.ID).join()
        ) {
          offline((list) =>
            [...(prev?.Workers ?? []), ...list]
              .filter((w) => !m.Workers.some((n) => n.ID === w.ID))
              .slice(0, 32)
              .map((w) => ({ ...w, State: "offline", Busy: false })),
          );
        }
        first = false;
        old = m;
        set(m);
        state("Connected");
        delay = 500;
      };
      socket.onclose = (event) => {
        if (!stopped && event.code === 1008) {
          cache.clear();
          location.reload();
          return;
        }
        if (stopped) return;
        state("Reconnecting");
        cache.invalidateQueries({ queryKey: ["jobs"] });
        timer = window.setTimeout(open, delay);
        delay = Math.min(10000, delay * 2);
      };
    }
    open();
    const disconnect = () => socket.close();
    window.addEventListener("offline", disconnect);
    return () => {
      window.removeEventListener("offline", disconnect);
      stopped = true;
      clearTimeout(timer);
      socket.close();
    };
  }, [cache]);
  return {
    live,
    status,
    events,
    workers: [...(live?.Workers ?? []), ...gone],
    jobs: [...(q.data?.Jobs ?? [])].reverse(),
    error: q.error,
  };
}
export type Data = ReturnType<typeof useCluster>;
export const labels: Record<string, string> = {
  assigned_round_robin: "Task assigned",
  accepted: "Result accepted",
  completed: "Result verified",
  computing: "Computation started",
  injected_disconnect: "Connection interrupted",
  heartbeat_expired: "Heartbeat expired",
  submitted: "Job submitted",
  canceled: "Job canceled",
  timed_out: "Deadline reached",
  lease_expired: "Lease expired",
  dead_letter: "Retry limit reached",
  coordinator_restart: "Coordinator restarted",
};
export function label(e: Log) {
  if (e.Event.startsWith("assigned_"))
    return e.Attempt > 1 ? "Task reassigned" : "Task assigned";
  return labels[e.Event] ?? e.Event.replaceAll("_", " ");
}
export const healthy = (w: Worker) => ["idle", "running"].includes(w.State);
export const name = (w: Worker) => "worker-" + w.ID.slice(0, 4).toLowerCase();
