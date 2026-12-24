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
test("placement, tile recovery, research and exports", async ({ page }) => {
  const dir = mkdtempSync(join(tmpdir(), "cf-research-")),
    db = join(dir, "test.db");
  const cluster = await start(db);
  const nav = (name) => page.getByRole("link", { name, exact: true }).click();
  const snap = async (name) => {
    if (process.env.CF_PHASE6) {
      await page.waitForTimeout(900);
      await page.screenshot({
        path: "../docs/images/" + name + ".jpg",
        quality: 91,
      });
    }
  };
  const errors = [];
  page.on("pageerror", (e) => {
    console.log(e.message);
    errors.push(e.message);
  });
  try {
    await page.goto(url);
    await page.locator("input[name=code]").fill(cluster.code);
    await page.keyboard.press("Enter");
    await nav("Scheduling Strategies");
    await page
      .locator(".choices button")
      .filter({ hasText: "Resource-Aware" })
      .click();
    await expect(page.locator(".choices [aria-pressed=true]")).toContainText(
      "Resource-Aware",
    );
    await page.locator(".slotrow input[name=weight]").first().fill("4");
    await page.locator(".slotrow button").first().click();
    await expect(page.getByRole("status")).toBeVisible();
    await nav("Workload Laboratory");
    await page.locator("select[name=kind]").selectOption("mandelbrot");
    await page.getByRole("button", { name: "Run workload" }).click();
    await expect(page.getByText(/complete · /)).toBeVisible();
    page.once("dialog", (d) => d.accept());
    await page.getByRole("button", { name: "Interrupt tile 1" }).click();
    await expect(page.getByText("16 complete · 0 remaining")).toBeVisible({
      timeout: 20000,
    });
    await expect(page.getByText(/Verified ·/)).toBeVisible();
    await expect(page.getByText("Task reassigned").first()).toBeVisible();
    await expect
      .poll(() =>
        page
          .locator("canvas")
          .evaluate(
            (el) => el.getContext("2d").getImageData(99, 99, 1, 1).data[3],
          ),
      )
      .toBe(255);
    await snap("tile-recovery");
    await page.locator("input[name=visual]").uncheck();
    await page.getByRole("button", { name: "Run workload" }).click();
    await expect(page.getByText(/Presentation pacing enabled/)).toHaveCount(0);
    await expect(page.getByText(/Verified ·/)).toBeVisible();
    await expect(page.locator(".lab canvas")).toBeVisible();
    await expect
      .poll(() =>
        page
          .locator("canvas")
          .evaluate(
            (el) => el.getContext("2d").getImageData(100, 100, 1, 1).data[3],
          ),
      )
      .toBe(255);
    await snap("mandelbrot");
    await nav("Scheduling Strategies");
    await expect(page.locator("tbody")).toContainText("Resource-Aware");
    await snap("scheduling");
    await nav("Research Laboratory");
    await expect(page.locator("tbody tr")).toHaveCount(5);
    await snap("research");
    if (process.env.CF_PHASE6) {
      await page
        .locator(".duo")
        .first()
        .evaluate((el) => el.scrollIntoView());
      await snap("scaling");
      await page.evaluate(() => window.scrollTo(0, 0));
    }
    await page.locator("[name=scenario]").selectOption("small");
    await page.locator("[name=workers]").selectOption("2");
    await page.locator("[name=reps]").fill("2");
    await page.getByRole("button", { name: "Run study" }).click();
    await expect(page.getByText(/completed · 10\/10/)).toBeVisible({
      timeout: 30000,
    });
    for (const name of ["CSV", "JSON"]) {
      const dl = page.waitForEvent("download");
      await page.getByRole("button", { name }).click();
      expect((await dl).suggestedFilename()).toContain(name.toLowerCase());
    }
    await page.locator("[name=scenario]").selectOption("failure");
    await page.getByRole("button", { name: "Run study" }).click();
    await page.getByRole("button", { name: "Cancel experiment" }).click();
    await expect(page.getByText(/canceled ·/)).toBeVisible({ timeout: 15000 });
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

test("history search and ordering precede pagination, expired cookies return to pairing", async ({
  page,
  context,
}) => {
  const dir = mkdtempSync(join(tmpdir(), "cf-pages-")),
    db = join(dir, "pages.db");
  const cluster = await start(db);
  try {
    await page.goto(url);
    await page.locator("[name=code]").fill(cluster.code);
    await page.keyboard.press("Enter");
    await expect(page.getByText("Connected", { exact: true })).toBeVisible();
    let first;
    for (let i = 0; i < 27; i++) {
      const response = await page.request.post(
        url + "/jobs?n=" + (500 - i) + "&parts=1",
        { headers: { "X-ClusterFlow": "dashboard" } },
      );
      expect(response.status()).toBe(202);
      if (!i) first = (await response.json()).ID;
    }
    await page.getByRole("link", { name: "Execution History" }).click();
    const rows = page.locator("tbody tr");
    await expect(rows).toHaveCount(25);
    await expect(rows.first()).toContainText("474");
    await page.getByLabel("Sort jobs").selectOption("Largest");
    await expect(rows.first()).toContainText("500");
    await page.getByRole("button", { name: "Next" }).click();
    await expect(rows).toHaveCount(2);
    await page.getByLabel("Search jobs").fill(first);
    await expect(rows).toHaveCount(1);
    await expect(rows.first()).toContainText("500");
    await context.clearCookies();
    await page.reload();
    await expect(page.getByLabel("Pairing code")).toBeVisible();
  } finally {
    await page.close();
    await cluster.stop();
    expect(cluster.children.every((c) => c.exitCode === 0)).toBe(true);
    unlinkSync(db);
    rmdirSync(dir);
  }
});
