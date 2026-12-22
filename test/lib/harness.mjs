// Test harness: starts an isolated Go service (temp storage, free port) and
// the frontend preview server pointing at it. Nothing in the repo's real
// storage is touched.

import { spawn, spawnSync } from 'node:child_process';
import { mkdtempSync, rmSync, writeFileSync, existsSync } from 'node:fs';
import net from 'node:net';
import os from 'node:os';
import path from 'node:path';
import { REPO_ROOT } from './skill-reference.mjs';

const GO_BIN = process.env.GO_BIN || path.join(os.homedir(), '.local', 'go', 'bin', 'go');
const NODE_BIN_DIR =
  process.env.NODE_BIN_DIR || path.join(os.homedir(), '.nvm', 'versions', 'node', 'v22.12.0', 'bin');
const PNPM = process.env.PNPM_BIN || path.join(NODE_BIN_DIR, 'pnpm');

function childEnv(extra = {}) {
  const env = { ...process.env };
  const parts = [NODE_BIN_DIR, path.join(os.homedir(), '.local', 'go', 'bin'), env.PATH || ''];
  env.PATH = parts.filter(Boolean).join(path.delimiter);
  return { ...env, ...extra };
}

export function freePort() {
  return new Promise((resolve, reject) => {
    const srv = net.createServer();
    srv.unref();
    srv.on('error', reject);
    srv.listen(0, '127.0.0.1', () => {
      const { port } = srv.address();
      srv.close(() => resolve(port));
    });
  });
}

async function waitForHttp(url, timeoutMs = 20000) {
  const start = Date.now();
  let lastErr;
  while (Date.now() - start < timeoutMs) {
    try {
      const res = await fetch(url);
      if (res.status < 500) return res;
      lastErr = new Error(`HTTP ${res.status}`);
    } catch (e) {
      lastErr = e;
    }
    await sleep(100);
  }
  throw new Error(`timeout waiting for ${url}: ${lastErr?.message}`);
}

export function sleep(ms) {
  return new Promise((r) => setTimeout(r, ms));
}

function run(cmd, args, opts = {}) {
  const res = spawnSync(cmd, args, {
    encoding: 'utf8',
    env: childEnv(opts.env),
    cwd: opts.cwd || REPO_ROOT,
    timeout: opts.timeout || 120000,
  });
  if (res.status !== 0) {
    throw new Error(
      `${cmd} ${args.join(' ')} failed (${res.status})\nSTDOUT:\n${res.stdout}\nSTDERR:\n${res.stderr}`,
    );
  }
  return res.stdout;
}

let serviceBinaryCache = null;
export function buildServiceBinary() {
  if (serviceBinaryCache && existsSync(serviceBinaryCache)) return serviceBinaryCache;
  const dir = mkdtempSync(path.join(os.tmpdir(), 'bsmart-test-bin-'));
  const bin = path.join(dir, 'bsmart-service');
  run(GO_BIN, ['build', '-o', bin, './cmd/server'], { cwd: path.join(REPO_ROOT, 'service') });
  serviceBinaryCache = bin;
  return bin;
}

export async function startService(opts = {}) {
  const bin = opts.binary || buildServiceBinary();
  const storageDir = opts.storageDir || mkdtempSync(path.join(os.tmpdir(), 'bsmart-test-storage-'));
  const port = opts.port || (await freePort());
  const workDir = mkdtempSync(path.join(os.tmpdir(), 'bsmart-test-conf-'));
  const confPath = path.join(workDir, 'conf.json');
  const logConfig = path.join(workDir, 'log4go.json');
  writeFileSync(
    logConfig,
    JSON.stringify({
      console: { enable: true, level: 'WARNING', pattern: '[%L] %M' },
      files: [],
      sockets: [],
    }),
  );
  writeFileSync(
    confPath,
    JSON.stringify({
      host: '127.0.0.1',
      port,
      storage_dir: storageDir,
      cors_origins: ['*'],
      log_config: logConfig,
    }),
  );
  const proc = spawn(bin, [], {
    cwd: workDir,
    env: childEnv({ SERVICE_CONFIG: confPath }),
    stdio: ['ignore', 'pipe', 'pipe'],
  });
  let output = '';
  proc.stdout.on('data', (d) => (output += d));
  proc.stderr.on('data', (d) => (output += d));
  const url = `http://127.0.0.1:${port}`;
  try {
    await waitForHttp(`${url}/api/health`);
  } catch (e) {
    proc.kill('SIGKILL');
    throw new Error(`${e.message}\nservice output:\n${output}`);
  }
  const stop = async () => {
    if (!proc.killed) {
      proc.kill('SIGTERM');
      await sleep(150);
      if (!proc.killed) proc.kill('SIGKILL');
    }
    if (!opts.keepFiles) {
      rmSync(storageDir, { recursive: true, force: true });
      rmSync(workDir, { recursive: true, force: true });
    }
  };
  return { url, port, storageDir, proc, stop, output: () => output };
}

let appBuildDone = false;
export function buildApp() {
  if (appBuildDone) return;
  run(PNPM, ['build'], { cwd: path.join(REPO_ROOT, 'app') });
  appBuildDone = true;
}

export async function startApp(serviceUrl, opts = {}) {
  if (!opts.skipBuild) buildApp();
  const port = opts.port || (await freePort());
  const appDir = path.join(REPO_ROOT, 'app');
  const proc = spawn(path.join(appDir, 'node_modules', '.bin', 'vite'), ['preview', '--strictPort'], {
    cwd: appDir,
    env: childEnv({
      PREVIEW_PORT: String(port),
      API_PROXY_TARGET: serviceUrl,
      VITE_API_BASE: '',
    }),
    stdio: ['ignore', 'pipe', 'pipe'],
  });
  let output = '';
  proc.stdout.on('data', (d) => (output += d));
  proc.stderr.on('data', (d) => (output += d));
  const url = `http://127.0.0.1:${port}`;
  try {
    await waitForHttp(url);
  } catch (e) {
    proc.kill('SIGKILL');
    throw new Error(`${e.message}\napp output:\n${output}`);
  }
  const stop = async () => {
    if (!proc.killed) {
      proc.kill('SIGTERM');
      await sleep(150);
      if (!proc.killed) proc.kill('SIGKILL');
    }
  };
  return { url, port, proc, stop, output: () => output };
}

export async function api(base, pathname, init) {
  const res = await fetch(base + pathname, init);
  const text = await res.text();
  let json = null;
  try {
    json = JSON.parse(text);
  } catch {
    /* not json */
  }
  return { status: res.status, headers: res.headers, text, json };
}

export async function postJSON(base, pathname, body) {
  return api(base, pathname, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(body),
  });
}

export function parseSSE(raw) {
  const events = [];
  for (const block of raw.split('\n\n')) {
    const lines = block.split('\n').filter((l) => l.startsWith('data:'));
    if (!lines.length) continue;
    const payload = lines.map((l) => l.slice(5).trim()).join('\n');
    try {
      events.push(JSON.parse(payload));
    } catch {
      /* ignore */
    }
  }
  return events;
}
