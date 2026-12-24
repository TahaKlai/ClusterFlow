import { chromium, expect } from "@playwright/test";
import { spawn, execFileSync } from "node:child_process";
import { once } from "node:events";
import { resolve } from "node:path";
import { existsSync } from "node:fs";
import { setTimeout as sleep } from "node:timers/promises";
const cwd = resolve(process.argv[2]);
if (
  existsSync(resolve(cwd, "bin/dashboard.db")) ||
  !existsSync(resolve(cwd, "THIRD_PARTY.txt"))
)
  throw Error("Expected a fresh extracted package");
const windows = process.platform === "win32";
const shell = windows ? "pwsh" : "sh";
const args = (name) => [
  ...(windows ? ["-NoProfile", "-File"] : []),
  "scripts/" + name + (windows ? ".ps1" : ".sh"),
];
const url = "http://127.0.0.1:50880";
const browser = await chromium.launch({ channel: "chrome" });
try {
  for (let cycle = 0; cycle < 2; cycle++) {
    const child = spawn(shell, args("start"), {
      cwd,
      windowsHide: true,
      stdio: ["ignore", "pipe", "inherit"],
    });
    const done = once(child, "exit");
    let output = "";
    child.stdout.on("data", (b) => (output += b));
    const page = await browser.newPage();
    try {
      for (
        let i = 0;
        i < 200 && !output.includes("pairing code:") && child.exitCode === null;
        i++
      )
        await sleep(100);
      const code = output.match(/pairing code: ([a-f0-9]{20})/)?.[1];
      if (!code) throw Error("package startup failed");
      await page.goto(url);
      await page.locator("[name=code]").fill(code);
      await page.keyboard.press("Enter");
      await expect(page.getByText("Connected", { exact: true })).toBeVisible();
      await expect(page.locator(".machine")).toHaveCount(4);
      if (!cycle) {
        await page.getByRole("link", { name: "Fault Tolerance" }).click();
        await page.getByRole("button", { name: "Start demonstration" }).click();
        page.once("dialog", (d) => d.accept());
        await page.getByRole("button", { name: "Interrupt worker" }).click();
        await expect(
          page.getByText("Task reassigned", { exact: true }),
        ).toBeVisible({ timeout: 15000 });
        await expect(page.getByText("2666668666667000000")).toBeVisible();
      } else {
        const history = await page.request.get(url + "/history", {
          headers: { "X-ClusterFlow": "dashboard" },
        });
        const rows = await history.json();
        expect(rows.length).toBe(1);
        expect(rows[0].Verified).toBe(true);
        expect(
          rows[0].History.some((e) => e.Event === "heartbeat_expired"),
        ).toBe(true);
      }
    } finally {
      await page.close();
      execFileSync(shell, args("stop"), { cwd, windowsHide: true });
      expect((await done)[0]).toBe(0);
    }
  }
  console.log(
    "Extracted package passed startup, recovery, persistence and shutdown",
  );
} finally {
  await browser.close();
}
