import { chromium } from "playwright";
const b = await chromium.launch({ args: ["--no-sandbox","--disable-dev-shm-usage","--disable-gpu","--force-color-profile=srgb"] });
const p = await b.newPage({ viewport: { width: 1440, height: 1440 } });
await p.goto("http://127.0.0.1:8100/video/film.html?plate=1&css=1", { waitUntil: "networkidle" });
await p.evaluate(() => window.READY);
await p.waitForTimeout(400);
await p.screenshot({ path: "out/bg.png" });
console.log("plate written");
await b.close(); process.exit(0);
