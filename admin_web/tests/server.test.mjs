import assert from 'node:assert/strict';
import http from 'node:http';
import { mkdtempSync, mkdirSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import test from 'node:test';

import { createAppServer } from '../server.mjs';

function makeTempSite() {
  const root = mkdtempSync(join(tmpdir(), 'vs-admin-web-'));
  const landing = join(root, 'landing-dist');
  const admin = join(root, 'admin-dist');
  mkdirSync(join(landing, 'assets'), { recursive: true });
  mkdirSync(join(admin, 'assets'), { recursive: true });
  writeFileSync(join(landing, 'index.html'), '<!doctype html><h1>Landing</h1></body>');
  writeFileSync(join(landing, 'assets', 'landing.js'), 'console.log("landing")');
  writeFileSync(join(admin, 'index.html'), '<!doctype html><h1>Admin</h1>');
  writeFileSync(join(admin, 'assets', 'admin.js'), 'console.log("admin")');
  writeFileSync(join(admin, 'landing-admin-link.js'), 'console.log("admin link")');
  return { root, landing, admin };
}

async function listen(server) {
  await new Promise((resolve) => server.listen(0, '127.0.0.1', resolve));
  const address = server.address();
  return `http://127.0.0.1:${address.port}`;
}

test('server routes landing, admin and api proxy', async (t) => {
  const { root, landing, admin } = makeTempSite();
  const upstreamHits = [];
  const upstream = http.createServer((req, res) => {
    upstreamHits.push({ url: req.url, method: req.method, cookie: req.headers.cookie });
    res.statusCode = 200;
    res.setHeader('Content-Type', 'application/json');
    res.setHeader('Set-Cookie', 'vs_refresh=test; Path=/api/v1/auth; HttpOnly');
    res.end(JSON.stringify({ ok: true, path: req.url }));
  });
  const upstreamBase = await listen(upstream);

  const server = createAppServer({ adminDist: admin, landingDist: landing, apiProxyTarget: upstreamBase });
  const base = await listen(server);

  t.after(async () => {
    await new Promise((resolve) => server.close(resolve));
    await new Promise((resolve) => upstream.close(resolve));
    rmSync(root, { recursive: true, force: true });
  });

  const landingRes = await fetch(`${base}/`);
  assert.equal(landingRes.status, 200);
  const landingHtml = await landingRes.text();
  assert.match(landingHtml, /Landing/);
  assert.match(landingHtml, /\/admin\/landing-admin-link\.js/);

  const adminLinkScript = await fetch(`${base}/admin/landing-admin-link.js`);
  assert.equal(adminLinkScript.status, 200);
  assert.match(adminLinkScript.headers.get('content-type') || '', /javascript/);

  const adminRes = await fetch(`${base}/admin/vendors`);
  assert.equal(adminRes.status, 200);
  assert.match(await adminRes.text(), /Admin/);
  assert.equal(adminRes.headers.get('x-content-type-options'), 'nosniff');

  const adminAsset = await fetch(`${base}/admin/assets/admin.js`);
  assert.equal(adminAsset.status, 200);
  assert.match(adminAsset.headers.get('content-type') || '', /javascript/);

  const apiRes = await fetch(`${base}/api/v1/auth/me`, {
    headers: { cookie: 'vs_refresh=abc' },
  });
  assert.equal(apiRes.status, 200);
  assert.equal(apiRes.headers.get('set-cookie'), 'vs_refresh=test; Path=/api/v1/auth; HttpOnly');
  const body = await apiRes.json();
  assert.equal(body.path, '/api/v1/auth/me');
  assert.equal(upstreamHits[0].url, '/api/v1/auth/me');

  const missing = await fetch(`${base}/admin/assets/missing.js`);
  assert.equal(missing.status, 404);
});
