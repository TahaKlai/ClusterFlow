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
  let stopping;
  function stop() {
    process.off("exit", stop);
    return (stopping ??= Promise.all(
      children.map(
        (c) =>
          new Promise((done) => {
            if (!c.pid || c.exitCode !== null || c.signalCode) return done();
            const fallback = setTimeout(() => c.kill(), 8500);
            c.once("exit", () => {
              clearTimeout(fallback);
              done();
            });
            c.stdin.end();
          }),
      ),
    ));
  }
  function launch(name, vars) {
    const env = {
      ...process.env,
      CF_MANAGED: "1",
      CF_WORKER_TOKEN: worker,
      CF_LEASE_MS: "25000",
      CF_TIMEOUT_MS: "45000",
      CF_DEMO_PASSES: "1",
      CF_DEMO_REPLAY: "0",
    };
    delete env.CF_API_TOKEN;
    delete env.CF_PAIR;
    if (env.CF_TLS_CA || env.CF_TLS_CERT || env.CF_TLS_KEY)
      throw Error(
        "TLS requires direct coordinator and worker launch. See API.md.",
      );
    if (name === "worker") delete env.CF_HISTORY_KEEP;
    const p = spawn(
      resolve(root, "bin", name + (process.platform === "win32" ? ".exe" : "")),
      [],
      {
        cwd: root,
        env: { ...env, ...vars },
        windowsHide: true,
        stdio: ["pipe", "ignore", "ignore"],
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
  await stop();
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
    "\nPress Ctrl+C or use the stop script for your platform.",
  );
  async function shutdown() {
    clearInterval(timer);
    await stop();
    process.exit(children.some((c) => c.exitCode !== 0) ? 1 : 0);
  }
  process.on("SIGINT", shutdown);
  process.on("SIGTERM", shutdown);
  const timer = setInterval(() => {
    if (existsSync(marker) || children[0].exitCode !== null) shutdown();
  }, 300);
}
