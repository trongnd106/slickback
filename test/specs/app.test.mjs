// Frontend (React app) end-to-end tests via Playwright + system Chrome.
// Runs the built bundle under `vite preview`, proxied to an isolated service.

import test, { after, before } from 'node:test';
import assert from 'node:assert/strict';
import { chromium } from 'playwright-core';
import { startApp, startService } from '../lib/harness.mjs';

const CHROME = process.env.CHROME_PATH || '/usr/bin/google-chrome';
const MINUS = '\u2212';

let svc;
let appSrv;
let browser;

before(async () => {
  svc = await startService();
  appSrv = await startApp(svc.url);
  browser = await chromium.launch({
    executablePath: CHROME,
    headless: true,
    args: ['--no-sandbox', '--disable-dev-shm-usage'],
  });
});

after(async () => {
  await browser?.close();
  await appSrv?.stop();
  await svc?.stop();
});

async function newPage(viewport = { width: 1280, height: 900 }) {
  const context = await browser.newContext({ viewport });
  const page = await context.newPage();
  const consoleErrors = [];
  page.on('console', (msg) => {
    if (msg.type() === 'error') consoleErrors.push(msg.text());
  });
  page.on('pageerror', (err) => consoleErrors.push(`pageerror: ${err.message}`));
  await page.goto(appSrv.url, { waitUntil: 'networkidle' });
  return { page, context, consoleErrors };
}

async function generateAndWait(page) {
  const respPromise = page.waitForResponse(
    (r) => r.url().includes('/api/chat/stream') && r.request().method() === 'POST',
  );
  await page.getByRole('button', { name: /Soạn đề \d+ câu/ }).click();
  const resp = await respPromise;
  assert.equal(resp.status(), 200);
  await page.waitForSelector('.paper-sheet');
  await page.waitForFunction(() => document.querySelectorAll('.problem-row').length > 0);
}

function problemExprs(page) {
  return page.$$eval('.problem-expr', (els) => els.map((e) => e.textContent.trim()));
}

test('load: form renders with skill defaults from /api/meta and no console errors', async () => {
  const { page, context, consoleErrors } = await newPage();
  try {
    await page.waitForSelector('.form-card');
    assert.equal(await page.locator('.hero-title').isVisible(), true);
    assert.equal(await page.locator('.form-title').textContent(), 'Thiết lập đề');
    assert.equal(await page.locator('.form-hint').textContent(), '20 phép tính · cộng & trừ');
    const slider = page.locator('input[aria-label="Học tới bài"]');
    assert.equal(await slider.inputValue(), '12');
    // scope ribbon shows 12 lessons in scope (out of 26)
    assert.equal(await page.locator('.scope-cell.in').count(), 12);
    assert.equal(await page.locator('.scope-cell').count(), 26);
    const facts = await page.$$eval('.hero-fact strong', (els) => els.map((e) => e.textContent));
    assert.deepEqual(facts, ['26', '20', '4']);
    assert.deepEqual(consoleErrors, []);
  } finally {
    await context.close();
  }
});

test('generate default worksheet: 20 problems, answers hidden then toggleable, 5 download files', async () => {
  const { page, context, consoleErrors } = await newPage();
  try {
    await generateAndWait(page);
    const exprs = await problemExprs(page);
    assert.equal(exprs.length, 20);
    for (const e of exprs) assert.match(e, /^[\d\s+−]+=\s*\?$/);

    // answers are hidden by default
    const answersHidden = await page.$eval('.problem-answer', (el) => getComputedStyle(el).opacity);
    assert.equal(answersHidden, '0');
    await page.locator('.answer-toggle').click();
    await page.waitForFunction(() => getComputedStyle(document.querySelector('.problem-answer')).opacity === '1');
    const answerText = await page.locator('.problem-answer').first().textContent();
    assert.match(answerText, /^=\s*\d+$/);

    // summary + coverage
    const summary = await page.locator('.assistant-text').textContent();
    assert.ok(summary.includes('bài 1-12'), summary);
    assert.equal(await page.locator('.cov-cell.hit').count(), 12);

    // download links (5) resolve through the app proxy
    const links = await page.$$eval('.dl-btn', (els) => els.map((a) => ({ href: a.getAttribute('href'), text: a.textContent })));
    assert.equal(links.length, 5);
    for (const l of links) {
      const r = await fetch(new URL(l.href, appSrv.url));
      assert.equal(r.status, 200, l.href);
    }
    const pdf = await fetch(new URL(links.find((l) => l.href.endsWith('.pdf')).href, appSrv.url));
    assert.equal(pdf.headers.get('content-type'), 'application/pdf');

    // annotation table lists all 20 problems with techniques
    await page.locator('.tech-details summary').click();
    assert.equal(await page.locator('.tech-table tr').count(), 20);
    const techText = await page.locator('.tech-table').textContent();
    assert.match(techText, /Bài \d+ \([+−] b=\d+ (KCT|BN|BL|MIX)\)/);
    assert.deepEqual(consoleErrors, []);
  } finally {
    await context.close();
  }
});

test('regenerate produces a different worksheet for the same scope', async () => {
  const { page, context } = await newPage();
  try {
    await generateAndWait(page);
    const first = await problemExprs(page);
    await page.getByRole('button', { name: /Tạo đề khác cùng phạm vi/ }).click();
    await page.waitForFunction(
      (prev) => {
        const now = [...document.querySelectorAll('.problem-expr')].map((e) => e.textContent.trim());
        return now.length === prev.length && now.join('|') !== prev.join('|');
      },
      first,
    );
    const second = await problemExprs(page);
    const overlap = second.filter((p) => first.includes(p)).length;
    assert.ok(overlap <= 1, `overlap ${overlap}`);
  } finally {
    await context.close();
  }
});

test('N<10: form warns subtraction is not learned and generated sheet has only +', async () => {
  const { page, context } = await newPage();
  try {
    await page.locator('input[aria-label="Học tới bài"]').fill('9');
    const warn = page.locator('.status-strip');
    await warn.waitFor();
    assert.ok((await warn.textContent()).includes('chưa học phép trừ'));
    assert.equal(await page.locator('.scope-cell.in').count(), 9);
    await generateAndWait(page);
    const exprs = await problemExprs(page);
    assert.equal(exprs.length, 20);
    for (const e of exprs) assert.ok(!e.includes(MINUS), `subtraction in ${e}`);
    const notes = await page.locator('.assistant-bubble').textContent();
    assert.ok(notes.includes('chưa học phép trừ'), notes);
  } finally {
    await context.close();
  }
});

test('range mode A-B: only lessons in [A,B] and label shown', async () => {
  const { page, context } = await newPage();
  try {
    await page.getByRole('button', { name: /Ôn khoảng A–B/ }).click();
    await page.locator('input[aria-label="Từ bài"]').fill('10');
    await page.locator('input[aria-label="Đến bài"]').fill('15');
    await generateAndWait(page);
    const head = await page.locator('.sheet-meta').textContent();
    assert.ok(head.includes('bài 10-15'), head);
    const exprs = await problemExprs(page);
    // subtraction-only scope: every problem uses − and never +
    for (const e of exprs) {
      assert.ok(e.includes(MINUS) && !e.includes('+'), e);
    }
    // coverage: 6 lessons in range covered
    assert.equal(await page.locator('.cov-cell.hit').count(), 6);
    for (const n of [10, 11, 12, 13, 14, 15]) {
      await page.locator(`.cov-cell[title^="Bài ${n} —"]`).waitFor();
      const cls = await page.locator(`.cov-cell[title^="Bài ${n} —"]`).getAttribute('class');
      assert.ok(cls.includes('hit'), `lesson ${n} covered`);
    }
  } finally {
    await context.close();
  }
});

test('advanced params: count=12, 2-digit operands, prefer subtraction reach the API and the sheet', async () => {
  const { page, context } = await newPage();
  try {
    await page.locator('.advanced-params summary').click();
    await page.locator('#count-input').fill('12');
    // digits default to [1,2,3]: toggle 1 and 3 off to keep only 2-digit operands
    await page.locator('.digit-chips[aria-label="Số chữ số"] button', { hasText: '1 chữ số' }).click();
    await page.locator('.digit-chips[aria-label="Số chữ số"] button', { hasText: '3 chữ số' }).click();
    const pressed = await page.$$eval('.digit-chips[aria-label="Số chữ số"] button', (els) =>
      els.map((e) => [e.textContent.trim(), e.getAttribute('aria-pressed')]),
    );
    assert.deepEqual(pressed, [
      ['1 chữ số', 'false'],
      ['2 chữ số', 'true'],
      ['3 chữ số', 'false'],
    ]);
    await page.locator('[aria-label="Ưu tiên toán tử"] button', { hasText: 'Ưu tiên trừ' }).click();
    assert.equal(await page.locator('.form-hint').textContent(), '12 phép tính · cộng & trừ');

    const reqPromise = page.waitForRequest(
      (r) => r.url().includes('/api/chat/stream') && r.method() === 'POST',
    );
    await generateAndWait(page);
    const req = await reqPromise;
    const body = JSON.parse(req.postData());
    assert.equal(body.count, 12);
    assert.deepEqual(body.digits, [2]);
    assert.equal(body.prefer_op, 'sub');

    const exprs = await problemExprs(page);
    assert.equal(exprs.length, 12);
    for (const e of exprs) {
      const nums = e.replace('= ?', '').match(/\d+/g).map(Number);
      for (const n of nums) assert.ok(n >= 10 && n <= 99, `${n} not 2-digit`);
    }
  } finally {
    await context.close();
  }
});

test('note chips fill the note, it is sent and echoed back in the library', async () => {
  const { page, context } = await newPage();
  try {
    await page.locator('.note-chips button', { hasText: 'Ưu tiên phép trừ' }).click();
    await page.locator('.note-chips button', { hasText: 'Câu khó dần về cuối' }).click();
    const noteValue = await page.locator('#note-input').inputValue();
    assert.ok(noteValue.toLowerCase().includes('ưu tiên phép trừ'), noteValue);
    assert.ok(noteValue.toLowerCase().includes('câu khó dần về cuối'), noteValue);

    const reqPromise = page.waitForRequest((r) => r.url().includes('/api/chat/stream') && r.method() === 'POST');
    await generateAndWait(page);
    const body = JSON.parse((await reqPromise).postData());
    assert.ok(body.note.toLowerCase().includes('ưu tiên phép trừ'));
    // note persisted on the worksheet record
    const ws = await page.evaluate(() => fetch('/api/worksheets').then((r) => r.json()));
    assert.ok(ws.items[0].note.toLowerCase().includes('ưu tiên phép trừ'), JSON.stringify(ws.items[0]));

    // library shows the note quote
    await page.locator('.nav-btn', { hasText: 'Thư viện' }).click();
    await page.waitForSelector('.ws-card');
    assert.ok((await page.locator('.ws-card-note').first().textContent()).toLowerCase().includes('ưu tiên phép trừ'));
  } finally {
    await context.close();
  }
});

test('library: list, search, open, delete', async () => {
  const { page, context } = await newPage();
  try {
    await generateAndWait(page);
    const wsBefore = await page.evaluate(() => fetch('/api/worksheets').then((r) => r.json()));
    const countBefore = wsBefore.items.length;

    await page.locator('.nav-btn', { hasText: 'Thư viện' }).click();
    await page.waitForSelector('.ws-card');
    const cards = await page.locator('.ws-card').count();
    assert.equal(cards, countBefore);

    // search narrows results
    await page.locator('input[aria-label="Tìm đề"]').fill('bài 1-12');
    await page.waitForFunction((n) => document.querySelectorAll('.ws-card').length < n, cards);
    const filtered = await page.locator('.ws-card').count();
    assert.ok(filtered >= 1 && filtered < cards);

    await page.locator('input[aria-label="Tìm đề"]').fill('khong-co-de-nay-dau-xyz');
    await page.waitForSelector('.empty-state');
    assert.ok((await page.locator('.empty-state h3').textContent()).includes('Không tìm thấy'));
    await page.locator('input[aria-label="Tìm đề"]').fill('');
    await page.waitForFunction((n) => document.querySelectorAll('.ws-card').length === n, cards);

    // open worksheet from library
    await page.locator('.ws-card').first().click();
    await page.waitForSelector('.paper-sheet');
    assert.equal(await page.locator('.problem-row').count(), 20);
    await page.locator('.side-card button', { hasText: 'Về thư viện' }).click();
    await page.waitForSelector('.ws-card');

    // delete first card
    const beforeDelete = await page.locator('.ws-card').count();
    await page.locator('.ws-delete').first().click();
    await page.waitForFunction((n) => document.querySelectorAll('.ws-card').length === n - 1, beforeDelete);
    const wsAfter = await page.evaluate(() => fetch('/api/worksheets').then((r) => r.json()));
    assert.equal(wsAfter.items.length, countBefore - 1);
  } finally {
    await context.close();
  }
});

test('network failure during generate shows a friendly error and keeps the form usable', async () => {
  const { page, context } = await newPage();
  try {
    await page.route('**/api/chat/stream', (route) => route.abort());
    await page.getByRole('button', { name: /Soạn đề \d+ câu/ }).click();
    await page.waitForSelector('.error-strip[role="alert"]');
    const text = await page.locator('.error-strip').textContent();
    assert.ok(text.length > 0);
    // form is usable again (button enabled)
    await page.waitForFunction(() => !document.querySelector('.btn-primary').disabled);
    await page.unroute('**/api/chat/stream');
    await generateAndWait(page);
    assert.equal(await page.locator('.problem-row').count(), 20);
  } finally {
    await context.close();
  }
});

test('mobile viewport (390px): no horizontal overflow on compose and worksheet views', async () => {
  const { page, context } = await newPage({ width: 390, height: 844 });
  try {
    const overflow = async () =>
      page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth);
    assert.ok((await overflow()) <= 1, `compose overflow ${await overflow()}px`);
    await generateAndWait(page);
    assert.ok((await overflow()) <= 1, `worksheet overflow ${await overflow()}px`);
  } finally {
    await context.close();
  }
});
