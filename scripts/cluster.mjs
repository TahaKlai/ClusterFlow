import { spawn } from "node:child_process";
import { randomBytes } from "node:crypto";
import { resolve } from "node:path";
import { fileURLToPath } from "node:url";
import { existsSync, unlinkSync } from "node:fs";
const root = fileURLToPath(new URL("../", import.meta.url));
const random = () => randomBytes(24).toString("hex");
export const url = "http://127.0.0.1:50880";
export async function start(db = "bin/dashboard.db") {
  const code = random().slice(0, 20),
    worker = random(),
    api = random();
  const children = [];
  function stop() {
    for (const c of children) if (c.exitCode === null && !c.killed) c.kill();
  }
  function launch(name, vars) {
    const env = {
      ...process.env,
      CF_WORKER_TOKEN: worker,
      CF_LEASE_MS: "25000",
      CF_TIMEOUT_MS: "45000",
      CF_DEMO_PASSES: "1",
      CF_DEMO_REPLAY: "0",
    };
    delete env.CF_API_TOKEN;
    delete env.CF_PAIR;
    const p = spawn(
      resolve(root, "bin", name + (process.platform === "win32" ? ".exe" : "")),
      [],
      {
        cwd: root,
        env: { ...env, ...vars },
        windowsHide: true,
        stdio: "ignore",
      },
    );
    children.push(p);
    p.on("error", (e) => {
      console.error(e.message);
      stop();
    });
  }
  process.once("exit", stop);
  launch("coordinator", { CF_DB: db, CF_API_TOKEN: api, CF_PAIR: code });
  for (let i = 0; i < 3; i++)
    launch("worker", { CF_CAPACITY: process.env.CF_CAPACITY || "2" });
  for (let i = 0; i < 100; i++) {
    await new Promise((r) => setTimeout(r, 150));
    if (children.some((c) => c.exitCode !== null || c.killed)) break;
    try {
      const r = await fetch(url + "/workers", {
        headers: { Authorization: "Bearer " + api },
        signal: AbortSignal.timeout(1000),
      });
      if (r.ok) {
        const workers = await r.json();
        if (
          workers.length === 3 &&
          children.slice(1).every((c) => workers.some((w) => w.PID === c.pid))
        )
          return { code, stop, children };
      }
    } catch {}
  }
  stop();
  throw Error(
    "Cluster failed to register. Check binaries, database and local ports 50551 / 50880.",
  );
}
if (
  process.argv[1] &&
  resolve(process.argv[1]) === fileURLToPath(import.meta.url)
) {
  const marker = resolve(root, "bin/dashboard.stop");
  if (existsSync(marker)) unlinkSync(marker);
  const { code, stop, children } = await start();
  console.log(
    "ClusterFlow",
    url,
    "\nLocal pairing code:",
    code,
    "\nPress Ctrl+C or run ./scripts/stop.ps1 to stop.",
  );
  function shutdown() {
    stop();
    process.exit();
  }
  process.on("SIGINT", shutdown);
  process.on("SIGTERM", shutdown);
  setInterval(() => {
    if (existsSync(marker) || children[0].exitCode !== null) shutdown();
  }, 300);
}
