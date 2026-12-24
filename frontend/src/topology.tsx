import { useEffect, useState, useRef } from "react";
import {
  ReactFlow,
  Controls,
  Handle,
  Position,
  getSmoothStepPath,
  Background,
  type EdgeProps,
  type NodeProps,
} from "@xyflow/react";
import { Cpu, Layers, Maximize, Minimize, Network, Server } from "lucide-react";
import { healthy, name, type Data, type Worker } from "./api";
function Machine({ data }: NodeProps) {
  const w = data.worker as Worker | undefined;
  const up = !w || healthy(w);
  return (
    <div
      tabIndex={w ? 0 : undefined}
      role={w ? "button" : undefined}
      onKeyDown={(e) => {
        if (w && (e.key === "Enter" || e.key === " ")) {
          e.preventDefault();
          e.stopPropagation();
          e.currentTarget.click();
        }
      }}
      className={
        "machine " + (!w ? "master" : !up ? "down" : w.Busy ? "busy" : "")
      }
    >
      {w && <Handle position={Position.Top} type="target" />}
      <span className="machineIcon">{w ? <Cpu /> : <Server />}</span>
      <div>
        <strong>{w ? name(w) : "Coordinator"}</strong>
        <small>
          {w ? (
            <>
              {w.Busy && up
                ? w.Tasks.length > 1
                  ? w.Tasks.length + " active"
                  : "Task #" + w.Task
                : w.State}{" "}
              · {w.Busy && up ? w.Tasks.length : 0}/{w.Capacity} slots
            </>
          ) : (
            <>
              <Layers size={13} /> {String(data.queue)} queued
            </>
          )}
        </small>
      </div>
      <i className={"dot " + (!up ? "bad" : w?.Busy ? "blue" : "")} />
      {!w && <Handle position={Position.Bottom} type="source" />}
    </div>
  );
}
function Wire(props: EdgeProps) {
  const [path] = getSmoothStepPath({ ...props, borderRadius: 18 });
  const d = props.data;
  const color = d?.down
    ? "var(--red)"
    : d?.retry
      ? "var(--amber)"
      : "var(--blue)";
  return (
    <>
      <path
        d={path}
        fill="none"
        stroke={color}
        strokeWidth="1.7"
        opacity=".8"
        strokeDasharray={d?.down ? "5 5" : undefined}
      />
      {["send", "receive"].map((key) =>
        d?.[key] ? (
          <circle
            key={key + String(d[key])}
            r={5}
            fill={key === "send" ? color : "var(--green)"}
          >
            <animateMotion
              path={path}
              dur=".9s"
              keyPoints={key === "send" ? "0;1" : "1;0"}
              keyTimes="0;1"
              calcMode="linear"
              fill="freeze"
            />
          </circle>
        ) : null,
      )}
    </>
  );
}
const nodeTypes = { machine: Machine },
  edgeTypes = { wire: Wire };
export function Topology({
  data,
  inspect,
  large = false,
}: {
  data: Data;
  inspect: (w: Worker) => void;
  large?: boolean;
}) {
  const [full, toggle] = useState(false);
  useEffect(() => {
    const key = (e: KeyboardEvent) => {
      if (e.key === "Escape") toggle(false);
    };
    window.addEventListener("keydown", key);
    return () => window.removeEventListener("keydown", key);
  }, []);
  const { workers, events, live } = data;
  const box = useRef<HTMLDivElement>(null);
  const [size, resize] = useState({ width: 0, height: 0 });
  useEffect(() => {
    const observer = new ResizeObserver(([entry]) =>
      resize({
        width: entry.contentRect.width,
        height: entry.contentRect.height,
      }),
    );
    observer.observe(box.current!);
    return () => observer.disconnect();
  }, []);
  const narrow = size.width < 515;
  const cols = Math.min(4, workers.length);
  const nodes = [
    {
      id: "root",
      type: "machine",
      position: { x: 0, y: 0 },
      data: { queue: live?.Tasks.queued ?? 0 },
      selectable: false,
    },
    ...workers.map((w, i) => ({
      id: w.ID,
      type: "machine",
      position: {
        x:
          ((i % cols) -
            (Math.min(cols, workers.length - Math.floor(i / cols) * cols) - 1) /
              2) *
            (narrow ? 152 : 237) +
          (narrow ? 31 : 0),
        y: 157 + Math.floor(i / cols) * 128,
      },
      data: { worker: w },
    })),
  ];
  const edges = workers.map((w) => {
    const recent = events.filter(
      (e) =>
        e.Worker === w.ID && Date.parse(live!.At) - Date.parse(e.At) < 1250,
    );
    const sent = recent.find((e) => e.Event.startsWith("assigned_"));
    return {
      id: w.ID,
      source: "root",
      target: w.ID,
      type: "wire",
      data: {
        down: !healthy(w),
        retry: (sent?.Attempt ?? 0) > 1,
        send: sent?.Sequence,
        receive: recent.find((e) => e.Event === "accepted")?.Sequence,
      },
    };
  });
  return (
    <section
      className={
        "panel graph " + (full ? "full " : "") + (large ? "large" : "")
      }
    >
      <h2>
        <Network />
        Cluster topology<span className="tag">LIVE</span>
        <button
          className="icon ml-auto"
          aria-label={full ? "Exit fullscreen" : "Fullscreen topology"}
          onClick={() => toggle(!full)}
        >
          {full ? <Minimize /> : <Maximize />}
        </button>
      </h2>
      <div className={"flow " + (narrow ? "narrow" : "")} ref={box}>
        {size.width > 0 && (
          <ReactFlow
            key={[full, workers.length, size.width, size.height].join("-")}
            nodes={nodes}
            edges={edges}
            nodeTypes={nodeTypes}
            edgeTypes={edgeTypes}
            fitView
            fitViewOptions={{
              padding: 0.1,
              maxZoom: Math.min(
                (size.width - 42) /
                  (Math.max(0, cols - 1) * (narrow ? 152 : 237) +
                    (narrow ? 136 : 198)),
                (size.height - 55) /
                  (250 + Math.floor((workers.length - 1) / 4) * 128),
                full ? 1.8 : large ? 1.35 : 1.07,
              ),
            }}
            minZoom={0.1}
            maxZoom={3}
            nodesDraggable={false}
            nodesConnectable={false}
            zoomOnScroll={large || full}
            onNodeClick={(_, n) => {
              if ("worker" in n.data) inspect(n.data.worker);
            }}
          >
            <Background gap={19} size={1} color="var(--grid)" />
            <Controls
              position="top-left"
              orientation="horizontal"
              showInteractive={false}
            />
          </ReactFlow>
        )}
      </div>
      <footer>
        {["Idle", "Processing", "Reassigned", "Disconnected"].map((x, i) => (
          <span key={x}>
            <i className={"dot " + ["", "blue", "warn", "bad"][i]} />
            {x}
          </span>
        ))}
      </footer>
    </section>
  );
}
