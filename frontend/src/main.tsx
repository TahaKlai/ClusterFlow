import { Research } from "./research";
import { Policies } from "./policies";
import { Render } from "./fractal";
import { ChartNoAxesCombined, SlidersHorizontal } from "lucide-react";
import { Component, useState, useEffect, useRef, type ReactNode } from "react";
import { createRoot } from "react-dom/client";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { HashRouter, NavLink, useLocation } from "react-router-dom";
import {
  LayoutDashboard,
  Network,
  Server,
  Layers,
  FlaskConical,
  ShieldCheck,
  History,
  Settings,
  PanelLeft,
  Sun,
  Moon,
  Plus,
  X,
  Radio,
  ChevronRight,
  Clock3,
  Menu,
  Activity,
} from "lucide-react";
import { api, useCluster, clock, type Worker } from "./api";
import {
  Form,
  JobDetail,
  JobTable,
  Recovery,
  WorkerDetail,
  Workers,
} from "./jobs";
import { Overview, Feed } from "./overview";
import { Topology } from "./topology";
import "@fontsource-variable/inter/index.css";
import "@xyflow/react/dist/style.css";
import "./style.css";

const pages = [
  ["", "Overview", LayoutDashboard],
  ["topology", "Cluster Topology", Network],
  ["workers", "Worker Nodes", Server],
  ["tasks", "Task Manager", Layers],
  ["laboratory", "Workload Laboratory", FlaskConical],
  ["recovery", "Fault Tolerance", ShieldCheck],
  ["scheduling", "Scheduling Strategies", SlidersHorizontal],
  ["research", "Research Laboratory", ChartNoAxesCombined],
  ["history", "Execution History", History],
  ["settings", "System Settings", Settings],
] as const;
const client = new QueryClient();
function Brand() {
  return (
    <div className="brand">
      <img src="/logo.svg" alt="" />
      ClusterFlow
    </div>
  );
}
function SignIn({ done }: { done: () => void }) {
  const [error, set] = useState("");
  return (
    <main className="signin">
      <section className="panel">
        <Brand />
        <form
          onSubmit={async (e) => {
            e.preventDefault();
            try {
              await api(
                "pair",
                "POST",
                String(new FormData(e.currentTarget).get("code")).trim(),
              );
              done();
            } catch {
              set("Pairing failed. Check the startup code and retry.");
            }
          }}
        >
          <h3>Connect to your cluster</h3>
          <label>
            Pairing code from the startup terminal (single use, 10 minutes).
            Restart for a new code.
            <input type="password" autoComplete="off" name="code" required />
          </label>
          {error && <p role="alert">{error}</p>}
          <button className="primary">Connect</button>
        </form>
      </section>
    </main>
  );
}
function Console() {
  const data = useCluster();
  const path = useLocation().pathname.slice(1);
  const title = pages.find(([key]) => key === path)?.[1] ?? "Overview";
  const [compact, collapse] = useState(false),
    [mobile, show] = useState(false);
  const [light, theme] = useState(localStorage.theme === "light");
  const [detail, select] = useState<{
    worker?: Worker;
    job?: string;
    form?: boolean;
  }>({});
  const dialog = useRef<HTMLDialogElement>(null);
  const open = (job: string) => {
    select({ job });
    dialog.current?.showModal();
  };
  const inspect = (worker: Worker) => {
    select({ worker });
    dialog.current?.showModal();
  };
  const toggle = () => {
    localStorage.theme = light ? "dark" : "light";
    theme(!light);
  };
  useEffect(() => {
    show(false);
    window.scrollTo(0, 0);
    dialog.current?.close();
    document.title = title + " · ClusterFlow";
  }, [title]);
  const m = data.live;
  const [focus, focusOn] = useState("");
  const experiment =
    data.jobs.find((j) => j.ID === focus) ??
    data.jobs.find((j) => j.Kind === "mandelbrot");
  return (
    <div
      className={
        "app " +
        (compact ? "compact " : "") +
        (light ? "light " : "") +
        (mobile ? "mobile" : "")
      }
    >
      <aside>
        <Brand />
        <nav>
          {pages.map(([key, text, Icon], i) => (
            <div key={key}>
              {[0, 3, 6, 8].includes(i) && (
                <small>
                  {i === 0
                    ? "Cluster"
                    : i === 3
                      ? "Operations"
                      : i === 6
                        ? "Research"
                        : "System"}
                </small>
              )}
              <NavLink to={"/" + key} title={text}>
                <Icon />
                <span>{text}</span>
              </NavLink>
            </div>
          ))}
        </nav>
        <div className="sidefoot">
          <Radio />
          <div>
            Local cluster<small>127.0.0.1:50880</small>
          </div>
        </div>
      </aside>
      {mobile && (
        <button
          className="shade"
          aria-label="Close navigation"
          onClick={() => show(false)}
        />
      )}
      <div className="workspace">
        <header>
          <button
            className="icon desktop"
            aria-label="Collapse sidebar"
            onClick={() => collapse(!compact)}
          >
            <PanelLeft />
          </button>
          <button
            className="icon mobilemenu"
            aria-label="Open navigation"
            onClick={() => show(true)}
          >
            <Menu />
          </button>
          <span className="crumb">
            Local cluster <ChevronRight />
          </span>
          <strong>{title}</strong>
          <span
            className={
              "connection ml-auto " +
              (data.status === "Connected" ? "green" : "amber")
            }
          >
            <i className="dot" />
            {data.status}
          </span>
          <span className="sync">
            <Clock3 />
            {m ? clock(m.At) : "Syncing"}
          </span>
          <button className="icon" aria-label="Switch theme" onClick={toggle}>
            {light ? <Moon /> : <Sun />}
          </button>
        </header>
        <main className="stack">
          <div className="title">
            <div>
              <h1>{path ? title : "Cluster overview"}</h1>
              <small>
                {path
                  ? "Local cluster · " +
                    (m?.Workers.length ?? 0) +
                    " registered workers"
                  : "Live infrastructure and workload metrics"}
              </small>
            </div>
            {path !== "laboratory" && path !== "settings" && (
              <button
                className="primary"
                onClick={() => {
                  select({ form: true });
                  dialog.current?.showModal();
                }}
              >
                <Plus />
                New task
              </button>
            )}
          </div>
          {(data.status === "Reconnecting" || data.error) && (
            <div role="alert">
              Connection interrupted. Retrying automatically.{" "}
              {data.error?.message}
              <button className="secondary" onClick={() => location.reload()}>
                Reconnect
              </button>
            </div>
          )}
          {path === "topology" ? (
            <>
              <Topology data={data} inspect={inspect} large />
              <Feed data={data} open={open} />
            </>
          ) : path === "workers" ? (
            <Workers data={data} inspect={inspect} />
          ) : path === "tasks" || path === "history" ? (
            <JobTable data={data} open={open} history={path === "history"} />
          ) : path === "scheduling" ? (
            <Policies data={data} />
          ) : path === "research" ? (
            <Research />
          ) : path === "laboratory" ? (
            <div className="lab">
              <Form lab open={(id) => focusOn(id)} />
              <div className="stack">
                {experiment ? (
                  <>
                    {experiment.Kind === "mandelbrot" && (
                      <Render job={experiment} />
                    )}
                    <section className="panel">
                      <JobDetail id={experiment.ID} data={data} embedded />
                    </section>
                  </>
                ) : (
                  <Feed data={data} open={open} />
                )}
              </div>
            </div>
          ) : path === "recovery" ? (
            <Recovery data={data} inspect={inspect} open={open} />
          ) : path === "settings" ? (
            <section className="panel">
              <h2>
                <Settings />
                Console preferences
              </h2>
              <div className="line">
                Appearance
                <button className="secondary" onClick={toggle}>
                  Switch to {light ? "dark" : "light"}
                </button>
              </div>
              <div className="line">
                Coordinator <code>{location.host}</code>
              </div>
              <div className="line">
                Event stream <strong>{data.status}</strong>
              </div>
              <div className="line">
                Rejected results since startup
                <strong>{m?.Rejected ?? "—"}</strong>
              </div>
              <p>
                The coordinator reads scheduling limits and credentials at
                startup. See API.md for configuration.
              </p>
            </section>
          ) : (
            <Overview data={data} inspect={inspect} open={open} />
          )}
          <small className="note">
            Metrics cover active and recent jobs · Offline workers observed this
            session · Times local
          </small>
        </main>
      </div>
      <dialog ref={dialog} onClose={() => select({})}>
        <div className="dialogHead">
          <Activity />
          Cluster inspector
          <button
            className="icon ml-auto"
            aria-label="Close inspector"
            onClick={() => dialog.current?.close()}
          >
            <X />
          </button>
        </div>
        {detail.form ? (
          <Form open={open} />
        ) : detail.job ? (
          <JobDetail data={data} id={detail.job} />
        ) : detail.worker ? (
          <WorkerDetail
            data={data}
            w={
              data.workers.find((w) => w.ID === detail.worker?.ID) ??
              detail.worker
            }
            open={open}
          />
        ) : null}
      </dialog>
    </div>
  );
}
function App() {
  const [state, set] = useState("loading");
  useEffect(() => {
    api("workers")
      .then(() => set("ready"))
      .catch((e) =>
        set(e.message === "Pairing required" ? "login" : "offline"),
      );
  }, []);
  return state === "ready" ? (
    <Console />
  ) : state === "login" ? (
    <SignIn done={() => set("ready")} />
  ) : (
    <main className="signin">
      {state === "loading" ? (
        "Connecting…"
      ) : (
        <button className="secondary" onClick={() => location.reload()}>
          Coordinator unavailable · Retry
        </button>
      )}
    </main>
  );
}
class Boundary extends Component<{ children: ReactNode }> {
  state = { failed: false };
  static getDerivedStateFromError() {
    return { failed: true };
  }
  render() {
    return this.state.failed ? (
      <button onClick={() => location.reload()}>Console error · Reload</button>
    ) : (
      this.props.children
    );
  }
}
createRoot(document.getElementById("root")!).render(
  <Boundary>
    <QueryClientProvider client={client}>
      <HashRouter>
        <App />
      </HashRouter>
    </QueryClientProvider>
  </Boundary>,
);
