import fs from "node:fs";
import assert from "node:assert/strict";
const raw = JSON.parse(
  fs
    .readFileSync(process.argv[2] || "benchmarks/runs.json", "utf8")
    .replace(/^\uFEFF/, ""),
);
const median = (a) => [...a].sort((a, b) => a - b)[Math.floor(a.length / 2)];
const names = {
  sequential: "Seq",
  round_robin: "RR",
  weighted: "WRR",
  least_loaded: "LL",
  resource: "RA",
  priority: "Age",
};
const keys = (list, key) => [...new Set(list.map((r) => r[key]))];
const fmt = (n, p = 2) => n.toFixed(p);
const out = [
  "# Measured conditions",
  "",
  "All times below are milliseconds. Each cell gives the median elapsed time of five batches and median absolute deviation. Bold identifies the lowest distributed median. Seq is a separate serial baseline. For failure conditions Seq executes clean inputs. It experiences no failure.",
  "",
  "RR = Round Robin, WRR = Weighted Round Robin, LL = Least Loaded, RA = Resource-Aware, Age = priority with aging.",
  "",
];
const csv = [
  "scenario,profile,workers,mode,slots,median_ms,mad_ms,jobs_sec,mean_latency_ms,p50,p95,p99,queue_ms,pick_us,utilization,fairness,speedup,efficiency,detect_ms,recover_ms,urgent_ms",
];
const groups = [];
for (const scenario of keys(raw, "Scenario")) {
  const modes = keys(
    raw.filter((r) => r.Scenario === scenario),
    "Mode",
  );
  out.push(
    "## " + scenario,
    "",
    "|Profile|Workers|" + modes.map((m) => names[m]).join("|") + "|",
    "|---|---:|" + modes.map(() => "---:").join("|") + "|",
  );
  for (const profile of ["equal", "varied"])
    for (const workers of [1, 2, 4, 8]) {
      const filtered = raw.filter(
        (r) =>
          r.Scenario === scenario &&
          r.Profile === profile &&
          r.Workers === workers,
      );
      if (!filtered.length) continue;
      const cells = [];
      for (const m of modes) {
        const a = filtered.filter((r) => r.Mode === m);
        assert.equal(a.length, 5);
        assert.equal(new Set(a.map((r) => r.Run)).size, 5);
        for (const r of a) {
          assert.equal(r.Latencies.length, 24);
          assert(Math.abs(r.JobsSec * r.TotalMS - 24000) < 1e-5);
          assert(Math.abs(r.Efficiency * r.Slots - r.Speedup) < 1e-5);
          if (m !== "sequential") {
            assert.equal(
              r.Counts.reduce((x, y) => x + y),
              24,
            );
            assert(
              r.Fairness > 0 &&
                r.Fairness <= 1.000001 &&
                r.Utilization >= 0 &&
                r.Utilization <= 1.000001,
            );
            if (scenario === "failure")
              assert(r.RecoveryMS > r.DetectionMS && r.DetectionMS > 0);
          }
        }
        const med = (k) => median(a.map((r) => r[k]));
        const time = med("TotalMS"),
          mad = median(a.map((r) => Math.abs(r.TotalMS - time)));
        const l = a.flatMap((r) => r.Latencies).sort((a, b) => a - b);
        const value = {
          m,
          time,
          mad,
          rate: med("JobsSec"),
          mean: l.reduce((a, b) => a + b) / l.length,
          p50: l[59],
          p95: l[113],
          p99: l[118],
          queue: med("QueueMS"),
          pick: med("PickUS"),
          util: med("Utilization"),
          fair: med("Fairness"),
          speed: med("Speedup"),
          eff: med("Efficiency"),
          detect: med("DetectionMS"),
          recovery: med("RecoveryMS"),
          urgent: med("HighMS"),
        };
        csv.push(
          [
            scenario,
            profile,
            workers,
            m,
            a[0].Slots,
            ...Object.values(value)
              .slice(1)
              .map((x) => fmt(x, 5)),
          ].join(","),
        );
        cells.push(value);
      }
      groups.push({ scenario, workers, profile, cells });
      const best = Math.min(...cells.slice(1).map((r) => r.time));
      out.push(
        "|" +
          profile +
          "|" +
          workers +
          "|" +
          cells
            .map((r) => {
              const b = r.time === best ? "**" : "";
              return b + fmt(r.time) + " ± " + fmt(r.mad) + b;
            })
            .join("|") +
          "|",
      );
    }
  out.push("");
}
assert.equal(raw.length, 955);
assert.equal(groups.length, 41);
fs.writeFileSync("benchmarks/conditions.md", out.join("\n"));
fs.writeFileSync("benchmarks/summary.csv", csv.join("\n") + "\n");
const colors = ["#52a4ff", "#34d7a0", "#efb44d", "#b59aff"];
const chart = [
  '<svg xmlns="http://www.w3.org/2000/svg" width="1000" height="430" viewBox="0 0 1000 430"><rect width="1000" height="430" rx="14" fill="#0c1422"/><g font-family="sans-serif" font-size="14" fill="#cddcf4">',
];
for (const [i, scenario] of ["small", "large"].entries()) {
  const x = i * 490 + 55;
  const rows = groups.filter(
    (g) => g.scenario === scenario && g.profile === "equal",
  );
  const scale = Math.ceil(
    Math.max(1, ...rows.flatMap((r) => r.cells.map((c) => c.speed))),
  );
  const py = (y) => 332 - (242 * y) / scale;
  chart.push(
    '<text x="' +
      x +
      '" y="39" font-size="19">' +
      (i ? "128 × 128 matrix products" : "20,000 Monte Carlo samples") +
      '</text><text x="' +
      x +
      '" y="63">Median paired speedup · equal capacity</text>',
  );
  for (let tick = 0; tick <= scale; tick++) {
    const y = py(tick);
    chart.push(
      '<text x="' +
        (x - 30) +
        '" y="' +
        (y + 4) +
        '">' +
        tick +
        '×</text><path d="M' +
        x +
        " " +
        y +
        'h400" stroke="' +
        (tick === 1 ? "#7086a3" : "#23334c") +
        '"/>',
    );
  }
  for (let k = 0; k < 4; k++) {
    const dots = rows.map((r, j) => [x + j * 130, py(r.cells[k + 1].speed)]);
    chart.push(
      '<polyline fill="none" stroke="' +
        colors[k] +
        '" stroke-width="2.5" points="' +
        dots.join(" ") +
        '"/>',
    );
    for (const [a, b] of dots)
      chart.push(
        '<circle cx="' +
          a +
          '" cy="' +
          b +
          '" r="4" fill="' +
          colors[k] +
          '"/>',
      );
    chart.push(
      '<text x="' +
        (x + k * 130) +
        '" y="355">' +
        rows[k].workers +
        '</text><text x="' +
        (x + k * 100) +
        '" y="409" fill="' +
        colors[k] +
        '">' +
        names[rows[0].cells[k + 1].m] +
        "</text>",
    );
  }
  chart.push(
    '<text x="' + (x + 105) + '" y="379">Local worker processes</text>',
  );
}
fs.writeFileSync("benchmarks/scaling.svg", chart.join("") + "</g></svg>");
console.log(out.join("\n"));
