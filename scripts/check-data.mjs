import { readFileSync } from "node:fs";
import assert from "node:assert/strict";
const rows = JSON.parse(readFileSync("benchmarks/runs.json", "utf8"));
const conditions = new Map();
const groups = new Map();
for (const row of rows) {
  const key = [row.Scenario, row.Profile, row.Workers].join("/");
  conditions.set(key, true);
  const id = key + "/" + row.Mode;
  if (!groups.has(id)) groups.set(id, new Map());
  const runs = groups.get(id);
  assert(!runs.has(row.Run));
  runs.set(row.Run, row);
  assert.equal(row.Latencies.length, 24);
}
assert.equal(conditions.size, 41);
assert.equal(groups.size, 191);
assert.equal(rows.length, 955);
const median = (a) => a.sort((a, b) => a - b)[2];
for (const [id, runs] of groups) {
  assert.equal(runs.size, 5);
  const baseline = groups.get(id.slice(0, id.lastIndexOf("/")) + "/sequential");
  if (!baseline) continue;
  const values = [...runs.values()];
  const ratios = values.map((r) => baseline.get(r.Run).TotalMS / r.TotalMS);
  if (id.startsWith("large/varied/8/")) {
    values.forEach((r, i) => assert(Math.abs(r.Speedup - ratios[i]) < 1e-8));
    console.log(
      id,
      median(ratios),
      median(values.map((r) => 24000 / r.TotalMS)),
      median(values.map((r) => r.TotalMS)),
    );
  }
}
console.log(
  rows.length,
  "batches",
  rows.reduce((a, r) => a + r.Latencies.length, 0),
  "jobs",
);
