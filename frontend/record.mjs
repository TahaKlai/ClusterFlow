// Capture only the paired application viewport. Run from the repository root.
import { chromium, expect } from "@playwright/test";
import { start, url } from "../scripts/cluster.mjs";
import { spawn } from "node:child_process";
import { once } from "node:events";
import { setTimeout as sleep } from "node:timers/promises";
import { mkdtempSync, unlinkSync, rmdirSync } from "node:fs";
import { join } from "node:path";
import { tmpdir } from "node:os";
const dir = mkdtempSync(join(tmpdir(), "cf-film-")),
  db = join(dir, "film.db");
const cluster = await start(db);
let browser,
  encoder,
  done,
  recording,
  caption = "",
  frames = 0;
try {
  browser = await chromium.launch({ channel: "chrome" });
  const p = await browser.newPage({ viewport: { width: 1440, height: 1000 } });
  p.setDefaultTimeout(10000);
  const button = (name) => p.getByRole("button", { name, exact: true }).click();
  const nav = (name) => p.getByRole("link", { name, exact: true }).click();
  await p.goto(url);
  await p.locator("[name=code]").fill(cluster.code);
  await p.keyboard.press("Enter");
  await expect(p.getByText("Connected", { exact: true })).toBeVisible();
  for (const parts of [2, 4, 3, 6, 1, 2, 4, 6]) {
    const r = await p.request.post(url + "/jobs?n=2000000&parts=" + parts, {
      headers: { "X-ClusterFlow": "dashboard" },
    });
    expect(r.status()).toBe(202);
    await sleep(380);
  }
  encoder = spawn(
    "ffmpeg",
    [
      "-loglevel",
      "error",
      "-y",
      "-f",
      "image2pipe",
      "-framerate",
      "8",
      "-i",
      "pipe:0",
      "-vf",
      "scale=1296:900",
      "-c:v",
      "libx264",
      "-threads",
      "2",
      "-crf",
      "20",
      "-pix_fmt",
      "yuv420p",
      "-movflags",
      "+faststart",
      "bin/ClusterFlow.mp4",
    ],
    { stdio: ["pipe", "ignore", "inherit"], windowsHide: true },
  );
  done = once(encoder, "exit");
  recording = true;
  const capture = (async () => {
    while (recording) {
      const now = Date.now();
      await p.evaluate((text) => {
        if (document.querySelector("[name=code]")) throw Error("unpaired");
        const tag =
          document.getElementById("caption") ||
          document.body.appendChild(document.createElement("div"));
        tag.id = "caption";
        tag.style.cssText =
          "pointer-events:none;position:fixed;bottom:18px;left:50%;transform:translateX(-50%);background:#07152afa;color:white;border:1px solid #4470a9;border-left:5px solid #39d9f6;white-space:nowrap;border-radius:10px;padding:14px 24px;font:600 22px Inter,sans-serif;z-index:2147483647";
        tag.innerText = text;
      }, caption);
      const b = await p.screenshot({
        type: "jpeg",
        quality: 88,
        timeout: 4000,
      });
      if (!encoder.stdin.write(b)) await once(encoder.stdin, "drain");
      frames++;
      await sleep(Math.max(0, 125 - Date.now() + now));
    }
  })();
  async function show(text, seconds) {
    caption = text;
    const end = frames + 8 * seconds;
    while (frames < end) await sleep(50);
  }
  await show("ClusterFlow   /   Live throughput from a local Go cluster", 6);
  await nav("Worker Nodes");
  await show("Three independent worker processes   ·   Two slots each", 5);
  await nav("Cluster Topology");
  await show("Each worker maintains a bidirectional gRPC stream", 6);
  await nav("Workload Laboratory");
  await show("Divide the sum of squares into independent ranges", 3);
  await button("Run workload");
  await expect(p.getByText("2666668666667000000")).toBeVisible();
  await show("The coordinator checks the sum against the closed form", 5);
  await p.keyboard.press("Escape");
  await p.locator("[name=kind]").selectOption("mandelbrot");
  await button("Run workload");
  caption = "Sixteen Mandelbrot tiles   ·   Presentation pacing enabled";
  await expect(p.getByText("16 complete · 0 remaining")).toBeVisible({
    timeout: 20000,
  });
  await expect(p.getByText(/Verified ·/)).toBeVisible();
  await show("Worker labels identify the source of each tile", 4);
  await nav("Fault Tolerance");
  await button("Start demonstration");
  await show(
    "A real computation holds its first reply for the failure drill",
    4,
  );
  p.once("dialog", (d) => d.accept());
  await button("Interrupt worker");
  caption =
    "Stream interrupted   ·   Watch for heartbeat expiry and reassignment";
  await expect(p.getByText("Task reassigned", { exact: true })).toBeVisible();
  await expect(p.getByText("2666668666667000000")).toBeVisible();
  await show("Two attempts   ·   One accepted result   ·   Sum verified", 6);
  await nav("Scheduling Strategies");
  await show(
    "Compare placement policies using worker load, capacity and weight",
    6,
  );
  await p
    .locator(".choices button")
    .filter({ hasText: "Resource-Aware" })
    .click();
  await show("Switch placement to Resource-Aware for new assignments", 4);
  await nav("Research Laboratory");
  await p.locator("[name=workers]").selectOption("8");
  await expect(p.locator("tbody tr")).toHaveCount(5);
  await show(
    "Recorded matrix experiment   ·   Eight local workers with varied slots",
    7,
  );
  await p
    .locator(".duo")
    .first()
    .evaluate((el) => el.scrollIntoView());
  await show(
    "Five timed repetitions per row   ·   All processes shared one host",
    6,
  );
  recording = false;
  await capture;
  encoder.stdin.end();
  expect((await done)[0]).toBe(0);
  console.log(frames / 8, "seconds");
} finally {
  recording = false;
  if (encoder?.exitCode === null) encoder.stdin.end();
  await browser?.close();
  await cluster.stop();
  unlinkSync(db);
  rmdirSync(dir);
}
