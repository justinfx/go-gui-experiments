// Runs the web bench (?bench=1) in headless Chrome and prints the metric lines.
// Usage: node tests/browser/bench-web.mjs http://localhost:8090
import { launch } from "./cdp.mjs";
const b = await launch((process.argv[2] || "http://localhost:8090") + "/?bench=1");
const t0 = Date.now();
while (!b.logs.some((l) => l.includes('"event":"done"')) && Date.now() - t0 < 120000) await new Promise((r) => setTimeout(r, 100));
b.logs.filter((l) => l.startsWith("GGUIX_METRIC")).forEach((l) => console.log(l));
await b.close();
