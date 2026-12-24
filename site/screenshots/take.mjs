// Takes the site's screenshots of the real dashboard, on made-up data from ./sample, and saves
// what `inferenced spend` prints for the same data. Never edit the results by hand.
//
//   task site:screenshots     (once before: npx playwright install chromium)
import { execFileSync, spawn } from "node:child_process";
import { mkdtempSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { chromium } from "playwright";

const root = join(import.meta.dirname, "../..");
const assets = join(root, "site/src/assets");
const dir = mkdtempSync(join(tmpdir(), "inferenced-"));
const config = join(dir, "config.yaml");
const url = "http://127.0.0.1:8789";

// A time zone where it is now between 16:00 and 17:00, so that "today" is a full working day.
let ahead = 16 - new Date().getUTCHours();
if (ahead > 12) ahead -= 24;
const TZ = ahead === 0 ? "Etc/GMT" : `Etc/GMT${ahead > 0 ? "-" : "+"}${Math.abs(ahead)}`;
const run = { cwd: root, env: { ...process.env, TZ }, encoding: "utf8", stdio: ["ignore", "pipe", "pipe"] };

let ui, browser;
try {
  writeFileSync(config, readFileSync(join(import.meta.dirname, "config.yaml"), "utf8").replace("LEDGER", join(dir, "ledger.db")));
  execFileSync("go", ["build", "-o", join(dir, "inferenced"), "./cmd/inferenced"], run);
  execFileSync("go", ["run", "./site/screenshots/sample", config], run);
  writeFileSync(join(assets, "spend.txt"), execFileSync(join(dir, "inferenced"), ["spend", "--period", "day", "--config", config], run));

  ui = spawn(join(dir, "inferenced"), ["ui", "--port", "8789", "--config", config], { ...run, stdio: "ignore" });
  browser = await chromium.launch({ executablePath: process.env.CHROMIUM });
  const open = async (width, height) => {
    const page = await browser.newPage({ viewport: { width, height }, deviceScaleFactor: 2, timezoneId: TZ });
    for (let tries = 0; ; tries++) {
      try {
        await page.goto(url);
        break;
      } catch (e) {
        if (tries === 20) throw e;
        await page.waitForTimeout(100);
      }
    }
    for (const row of ["#subjects .subj", "#artifacts .clickable", "#by-model tr", "#live tr"]) await page.waitForSelector(row);
    return page;
  };

  // From the top of one element to the bottom of another, with a margin.
  const shoot = async (page, name, first, last, below = 24) => {
    await page.evaluate(() => scrollTo(0, 0));
    const [from, to] = [await page.locator(first).boundingBox(), await page.locator(last).boundingBox()];
    const clip = { x: from.x - 24, y: from.y - 24, width: from.width + 48, height: to.y + to.height - from.y + 24 + below };
    await page.screenshot({ path: join(assets, name), fullPage: true, clip });
  };

  const wide = await open(1152, 760);
  await wide.screenshot({ path: join(assets, "dashboard.png") });

  await wide.click("#subjects .subj-head");
  await shoot(wide, "limit-editor.png", "section:has(#subjects)", "#subjects");

  await wide.click("#live tr");
  await wide.waitForSelector("#live .detail");
  await shoot(wide, "request.png", "section:has(#live)", "#live tr:nth-child(4)", 0);

  // Only the limits fit a phone: the tables below them run off its side.
  const narrow = await open(480, 760);
  const { y, height } = await narrow.locator("#subjects").boundingBox();
  await narrow.screenshot({ path: join(assets, "dashboard-phone.png"), clip: { x: 0, y: 0, width: 480, height: y + height + 24 } });
} finally {
  await browser?.close();
  ui?.kill();
  rmSync(dir, { recursive: true });
}
