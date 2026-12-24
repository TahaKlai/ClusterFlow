import { test, expect } from "@playwright/test";
import { start, url } from "../../scripts/cluster.mjs";
import { mkdtempSync, unlinkSync, rmdirSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";

test("authenticated console and distributed workflows", async ({
  page,
  context,
}) => {
  const dir = mkdtempSync(join(tmpdir(), "cf-test-")),
    db = join(dir, "test.db");
  const cluster = await start(db);
  const errors = [];
  page.on("pageerror", (e) => {
    console.log(e.message);
    errors.push(e.message);
  });
  const button = (name) => page.getByRole("button", { name, exact: true });
  const nav = (name) => page.getByRole("link", { name, exact: true }).click();
  const shot = async (name) => {
    if (process.env.CF_SCREENSHOTS) {
      await page.waitForTimeout(500);
      await page.screenshot({
        path: "../docs/images/" + name + ".jpg",
        quality: 90,
      });
    }
  };
  const close = () => page.keyboard.press("Escape");
  const login = async () => {
    await page.goto(url);
    await page.locator("input[name=code]").fill(cluster.code);
    await page.keyboard.press("Enter");
    await expect(page.getByText("Connected", { exact: true })).toBeVisible();
  };
  try {
    await login();
    await expect(page.locator(".machine")).toHaveCount(4);
    await expect(page.getByText("No jobs submitted")).toBeVisible();

    await nav("Workload Laboratory");
    await button("Run workload").click();
    await expect(page.getByText("2666668666667000000")).toBeVisible();
    await close();
    await nav("Fault Tolerance");
    await button("Start demonstration").click();
    await button("Inspect active job").click();
    await button("Cancel job").click();
    await expect(page.locator("dialog .pill")).toHaveText("canceled");
    await close();
    await expect(page.locator(".machine")).toHaveCount(4);
    await button("Start demonstration").click();
    page.once("dialog", (d) => d.accept());
    await button("Interrupt worker").click();
    await expect(
      page.getByText("Heartbeat expired", { exact: true }),
    ).toBeVisible();
    await expect(
      page.getByText("Task reassigned", { exact: true }),
    ).toBeVisible();
    await expect(page.getByText("2666668666667000000")).toBeVisible();
    await expect(page.getByText("2 / 1", { exact: true })).toBeVisible();
    await shot("recovery");
    await nav("Worker Nodes");
    await expect(page.locator(".workers button")).toHaveCount(3);
    await page.locator(".workers button").first().click();
    await expect(page.getByText("Registered", { exact: true })).toBeVisible();
    await shot("worker");
    await close();
    await nav("Cluster Topology");
    await shot("topology");
    await button("Fullscreen topology").click();
    await expect(page.locator(".graph.full")).toBeVisible();
    await close();
    await page.locator(".machine").nth(1).click();
    await expect(page.getByText("Registered", { exact: true })).toBeVisible();
    await close();
    await nav("Execution History");
    await expect(page.locator("tbody tr")).toHaveCount(3);
    await nav("System Settings");
    await button("Switch to light").click();
    await button("Switch to dark").click();
    await nav("Overview");
    for (const parts of [2, 3, 7, 5, 3, 1, 6, 8, 4, 9, 3, 5]) {
      const r = await context.request.post(
        url + "/jobs?n=2000000&parts=" + parts,
        { headers: { "X-ClusterFlow": "dashboard" } },
      );
      expect(r.status()).toBe(202);
      await page.waitForTimeout(330);
    }
    await expect(page.locator(".metric").nth(1).locator("b")).toContainText(
      "60",
    );
    await shot("overview");
    await nav("Task Manager");
    await shot("tasks");
    await button("Next").click();
    await expect(page.getByText("Page 2")).toBeVisible();
    await button("New task").click();
    await page.locator("input[name=n]").fill("0");
    await button("Run workload").click();
    expect(
      await page
        .locator("input[name=n]")
        .evaluate((el) => el.validity.rangeUnderflow),
    ).toBe(true);
    await close();
    await nav("Overview");
    for (const [width, height] of [
      [1280, 760],
      [390, 844],
    ]) {
      await page.setViewportSize({ width, height });

      expect(
        await page.evaluate(() => document.documentElement.scrollWidth),
      ).toBe(width);
      const flow = page.locator(".flow");
      await expect
        .poll(() =>
          flow.evaluate((el) => {
            const box = el.getBoundingClientRect();
            return [...el.querySelectorAll(".machine")].filter((n) => {
              const r = n.getBoundingClientRect();
              return (
                r.width > 0 &&
                r.left >= box.left &&
                r.right <= box.right &&
                r.bottom <= box.bottom
              );
            }).length;
          }),
        )
        .toBe(4);
    }
    await button("Open navigation").click();
    await nav("Worker Nodes");
    await expect(page.locator("h1")).toHaveText("Worker Nodes");
    await page.setViewportSize({ width: 1440, height: 1000 });
    await context.setOffline(true);
    await page.evaluate(() => window.dispatchEvent(new Event("offline")));
    await expect(page.getByText("Reconnecting", { exact: true })).toBeVisible({
      timeout: 5000,
    });
    await context.setOffline(false);
    await expect(page.getByText("Connected", { exact: true })).toBeVisible({
      timeout: 15000,
    });
    expect(errors).toEqual([]);
  } finally {
    await page.close();
    cluster.stop();
    await Promise.all(
      cluster.children.map((c) =>
        c.exitCode !== null || c.signalCode
          ? null
          : new Promise((r) => c.once("exit", r)),
      ),
    );
    unlinkSync(db);
    rmdirSync(dir);
  }
});

test("pairing and submission components reject invalid inputs", async ({
  page,
}) => {
  const dir = mkdtempSync(join(tmpdir(), "cf-component-")),
    db = join(dir, "test.db");
  const cluster = await start(db);
  try {
    await page.goto(url);
    await page.getByLabel("Pairing code").fill("invalid");
    await page.getByRole("button", { name: "Connect" }).click();
    await expect(page.getByRole("alert")).toContainText("Pairing failed");
    await page.waitForTimeout(1050);
    await page.getByLabel("Pairing code").fill(cluster.code);
    await page.getByRole("button", { name: "Connect" }).click();
    await page.getByRole("button", { name: "New task" }).click();
    await page.locator("input[name=n]").fill("2");
    await page.getByRole("button", { name: "Run workload" }).click();
    await expect(page.getByRole("alert")).toContainText("parts");
    await page.keyboard.press("Escape");
    await page.getByRole("button", { name: "Collapse sidebar" }).click();
    await page.locator(".machine[role=button]").first().press("Enter");
    await expect(page.getByRole("dialog")).toContainText("Last heartbeat");
  } finally {
    await page.close();
    cluster.stop();
    await Promise.all(
      cluster.children.map((c) =>
        c.exitCode !== null || c.signalCode
          ? null
          : new Promise((r) => c.once("exit", r)),
      ),
    );
    unlinkSync(db);
    rmdirSync(dir);
  }
});
