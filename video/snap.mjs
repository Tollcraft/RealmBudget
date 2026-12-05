/* Snapshot stills of the film at given times, for QA.
 *
 *   node snap.mjs out/stills 0 2 4 6 ...      (times in seconds)
 *   node snap.mjs out/stills --beats          (one frame per beat)
 */
import { chromium } from "playwright";
import fs from "node:fs";
import path from "node:path";

const [dirArg, ...rest] = process.argv.slice(2);
const outDir = path.resolve(dirArg || "out/stills");
fs.mkdirSync(outDir, { recursive: true });

const byBeat = rest.includes("--beats");
const times = byBeat
  ? Array.from({ length: 56 }, (_, k) => +(k * 0.5 + 0.12).toFixed(3))
  : rest.map(Number).filter((n) => !Number.isNaN(n));

const url = process.env.FILM_URL || "http://127.0.0.1:8100/video/film.html";

const browser = await chromium.launch({
  args: ["--no-sandbox", "--disable-dev-shm-usage", "--disable-gpu", "--force-color-profile=srgb", "--font-render-hinting=none"]
});
const page = await browser.newPage({ viewport: { width: 1440, height: 1440 }, deviceScaleFactor: 1 });
page.on("pageerror", (e) => console.error("pageerror", String(e)));
page.on("console", (m) => { if (m.type() === "error") console.error("console", m.text()); });
await page.goto(url, { waitUntil: "networkidle" });
await page.evaluate(() => window.READY);

for (const t of times) {
  await page.evaluate((tt) => window.seek(tt), t);
  await page.evaluate(() => new Promise((r) => requestAnimationFrame(() => requestAnimationFrame(r))));
  const name = `t${t.toFixed(2).replace(".", "_")}.png`;
  await page.screenshot({ path: path.join(outDir, name) });
}
console.log(JSON.stringify({ outDir, count: times.length }));
await browser.close();
process.exit(0);
