/* Render subframes of the film to PNG.
 *
 *   node render.mjs --from 0 --to 120 --dir out/png/seg00
 *
 * 4 subframes per frame, centred on the frame time, so ffmpeg tmix can build
 * a 180 degree shutter. Every subframe is seek(t), so frames are independent
 * and a segment can be re-rendered alone.
 */
import { chromium } from "playwright";
import fs from "node:fs";
import path from "node:path";

function arg(name, fallback) {
  const i = process.argv.indexOf("--" + name);
  return i >= 0 ? process.argv[i + 1] : fallback;
}

const from = Number(arg("from", 0));
const to = Number(arg("to", 120));
const dir = path.resolve(arg("dir", "out/png/seg"));
const sub = Number(arg("sub", 4));
const fps = Number(arg("fps", 60));
const url = process.env.FILM_URL || "http://127.0.0.1:8100/video/film.html";

fs.mkdirSync(dir, { recursive: true });

let browser = null;
let page = null;

async function boot() {
  browser = await chromium.launch({
    args: ["--no-sandbox", "--disable-dev-shm-usage", "--disable-gpu", "--force-color-profile=srgb", "--font-render-hinting=none"]
  });
  page = await browser.newPage({ viewport: { width: 1440, height: 1440 }, deviceScaleFactor: 1 });
  page.on("pageerror", (e) => console.error("pageerror", String(e)));
  await page.goto(url, { waitUntil: "networkidle" });
  await page.evaluate(() => window.READY);
}

await boot();

let shot = 0;
const started = Date.now();

for (let f = from; f < to; f++) {
  for (let j = 0; j < sub; j++) {
    const t = (f + (j - (sub - 1) / 2) / sub) / fps;
    const file = path.join(dir, String(shot).padStart(5, "0") + ".png");
    for (let attempt = 0; attempt < 3; attempt++) {
      try {
        await page.evaluate((tt) => window.seek(tt), t);
        await page.screenshot({ path: file });
        break;
      } catch (e) {
        console.error("retry", f, j, String(e).split("\n")[0]);
        try { await browser.close(); } catch (_) {}
        await boot();
      }
    }
    shot++;
  }
  if (f % 30 === 0) {
    const rate = (Date.now() - started) / Math.max(1, shot);
    console.error(`frame ${f}/${to} · ${rate.toFixed(0)} ms/subframe`);
  }
}

await browser.close();
console.log(JSON.stringify({ dir, frames: to - from, subframes: shot }));
process.exit(0);
