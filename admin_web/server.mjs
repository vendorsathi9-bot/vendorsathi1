import http from 'node:http';
import { createReadStream, existsSync, readFileSync, statSync } from 'node:fs';
import { extname, join, normalize, resolve } from 'node:path';
import { fileURLToPath, pathToFileURL } from 'node:url';
import { Readable } from 'node:stream';

const __filename = fileURLToPath(import.meta.url);
const __dirname = resolve(__filename, '..');

export const DEFAULT_PORT = Number(process.env.PORT || process.env.WEB_PORT || 4173);
export const API_PROXY_TARGET = process.env.API_PROXY_TARGET || 'http://127.0.0.1:8080';
export const LANDING_ADMIN_LINK_ENABLED = process.env.LANDING_ADMIN_LINK_ENABLED !== 'false';
export const LANDING_ADMIN_LINK_SCRIPT = '/admin/landing-admin-link.js';
export const LANDING_DIST = resolve(__dirname, '../development/landing/dist');
export const ADMIN_DIST = resolve(__dirname, 'dist');

const MIME_TYPES = {
  '.css': 'text/css; charset=utf-8',
  '.gif': 'image/gif',
  '.html': 'text/html; charset=utf-8',
  '.ico': 'image/x-icon',
  '.jpeg': 'image/jpeg',
  '.jpg': 'image/jpeg',
  '.js': 'text/javascript; charset=utf-8',
  '.json': 'application/json; charset=utf-8',
  '.map': 'application/json; charset=utf-8',
  '.mjs': 'text/javascript; charset=utf-8',
  '.png': 'image/png',
  '.svg': 'image/svg+xml',
  '.txt': 'text/plain; charset=utf-8',
  '.webp': 'image/webp',
  '.woff': 'font/woff',
  '.woff2': 'font/woff2',
};

const HOP_BY_HOP = new Set([
  'connection',
  'keep-alive',
  'proxy-authenticate',
  'proxy-authorization',
  'te',
  'trailer',
  'transfer-encoding',
  'upgrade',
]);

export function getContentType(filePath) {
  return MIME_TYPES[extname(filePath).toLowerCase()] || 'application/octet-stream';
}

export function isPathInside(parent, child) {
  const normalizedParent = normalize(resolve(parent));
  const normalizedChild = normalize(resolve(child));
  return normalizedChild === normalizedParent || normalizedChild.startsWith(`${normalizedParent}/`);
}

export function resolveStaticFile(rootDir, urlPathname) {
  const decoded = decodeURIComponent(urlPathname.split('?')[0]);
  const relative = decoded.replace(/^\/+/, '');
  const candidate = resolve(rootDir, relative);
  if (!isPathInside(rootDir, candidate)) return null;
  if (existsSync(candidate) && statSync(candidate).isFile()) return candidate;
  return null;
}

export function applySecurityHeaders(res, { isHtml = false } = {}) {
  res.setHeader('X-Content-Type-Options', 'nosniff');
  res.setHeader('Referrer-Policy', 'strict-origin-when-cross-origin');
  res.setHeader('X-Frame-Options', 'SAMEORIGIN');
  res.setHeader('Permissions-Policy', 'camera=(), microphone=(), geolocation=()');
  res.setHeader('Cross-Origin-Opener-Policy', 'same-origin');
  res.setHeader('Cross-Origin-Resource-Policy', 'same-origin');
  if (isHtml) {
    res.setHeader(
      'Content-Security-Policy',
      [
        "default-src 'self'",
        "base-uri 'self'",
        "frame-ancestors 'self'",
        "object-src 'none'",
        "img-src 'self' data: blob: https:",
        "style-src 'self' 'unsafe-inline' https://fonts.googleapis.com",
        "font-src 'self' data: https://fonts.gstatic.com",
        "script-src 'self'",
        "connect-src 'self' https:",
      ].join('; '),
    );
  }
}

function sendText(res, status, message) {
  applySecurityHeaders(res, { isHtml: false });
  res.statusCode = status;
  res.setHeader('Content-Type', 'text/plain; charset=utf-8');
  res.end(message);
}

function landingHtmlWithAdminLink(filePath) {
  const html = readFileSync(filePath, 'utf8');
  if (html.includes(LANDING_ADMIN_LINK_SCRIPT)) return html;
  const tag = `<script src="${LANDING_ADMIN_LINK_SCRIPT}" defer></script>`;
  return /<\/body>/i.test(html) ? html.replace(/<\/body>/i, `${tag}</body>`) : `${html}${tag}`;
}

function serveFile(req, res, filePath, status = 200, { injectAdminLink = false } = {}) {
  const contentType = getContentType(filePath);
  const isHtml = contentType.startsWith('text/html');
  applySecurityHeaders(res, { isHtml });
  res.statusCode = status;
  res.setHeader('Content-Type', contentType);
  if (req.method === 'HEAD') {
    res.end();
    return;
  }
  if (injectAdminLink) {
    res.end(landingHtmlWithAdminLink(filePath));
    return;
  }
  createReadStream(filePath).on('error', () => {
    if (!res.headersSent) sendText(res, 500, 'Internal Server Error');
    else res.end();
  }).pipe(res);
}

function sanitizeProxyHeaders(reqHeaders) {
  const headers = new Headers();
  for (const [key, value] of Object.entries(reqHeaders)) {
    if (value === undefined) continue;
    const lower = key.toLowerCase();
    if (HOP_BY_HOP.has(lower) || lower === 'host' || lower === 'content-length') continue;
    if (Array.isArray(value)) {
      for (const item of value) headers.append(key, item);
    } else {
      headers.set(key, value);
    }
  }
  return headers;
}

async function readRequestBody(req) {
  if (req.method === 'GET' || req.method === 'HEAD') return undefined;
  const chunks = [];
  for await (const chunk of req) chunks.push(chunk);
  if (chunks.length === 0) return undefined;
  return Buffer.concat(chunks);
}

export async function proxyApiRequest(req, res, target = API_PROXY_TARGET) {
  const url = new URL(req.url || '/', 'http://localhost');
  const targetUrl = new URL(url.pathname + url.search, target);
  const controller = new AbortController();
  const timeout = setTimeout(() => controller.abort(), 30_000);

  try {
    const body = await readRequestBody(req);
    const headers = sanitizeProxyHeaders(req.headers);
    const upstream = await fetch(targetUrl, {
      method: req.method,
      headers,
      body,
      redirect: 'manual',
      signal: controller.signal,
    });

    applySecurityHeaders(res, { isHtml: false });
    res.statusCode = upstream.status;
    upstream.headers.forEach((value, key) => {
      const lower = key.toLowerCase();
      if (HOP_BY_HOP.has(lower)) return;
      if (lower === 'set-cookie') return;
      res.setHeader(key, value);
    });
    const setCookie = typeof upstream.headers.getSetCookie === 'function'
      ? upstream.headers.getSetCookie()
      : [];
    if (setCookie.length > 0) res.setHeader('Set-Cookie', setCookie);

    if (req.method === 'HEAD') {
      res.end();
      return;
    }

    if (!upstream.body) {
      res.end();
      return;
    }

    Readable.fromWeb(upstream.body).pipe(res);
  } catch {
    if (!res.headersSent) sendText(res, 502, 'Bad Gateway');
    else res.end();
  } finally {
    clearTimeout(timeout);
  }
}

export function createAppServer({
  adminDist = ADMIN_DIST,
  landingDist = LANDING_DIST,
  apiProxyTarget = API_PROXY_TARGET,
  landingAdminLinkEnabled = LANDING_ADMIN_LINK_ENABLED,
} = {}) {
  return http.createServer(async (req, res) => {
    try {
      const method = req.method || 'GET';
      if (method !== 'GET' && method !== 'HEAD' && !req.url?.startsWith('/api/v1/')) {
        sendText(res, 405, 'Method Not Allowed');
        return;
      }

      const url = new URL(req.url || '/', 'http://localhost');
      const pathname = url.pathname;

      if (pathname.startsWith('/api/v1/')) {
        await proxyApiRequest(req, res, apiProxyTarget);
        return;
      }

      if (pathname === '/admin') {
        res.statusCode = 302;
        res.setHeader('Location', '/admin/');
        res.end();
        return;
      }

      if (pathname === '/admin/' || pathname.startsWith('/admin/')) {
        const adminRelative = pathname.replace(/^\/admin\/?/, '/');
        const staticFile = resolveStaticFile(adminDist, adminRelative);
        if (staticFile) {
          serveFile(req, res, staticFile);
          return;
        }
        const hasExtension = extname(pathname).length > 0;
        if (hasExtension) {
          sendText(res, 404, 'Not Found');
          return;
        }
        const adminIndex = join(adminDist, 'index.html');
        if (existsSync(adminIndex)) {
          serveFile(req, res, adminIndex);
          return;
        }
        sendText(res, 503, 'Admin build not available');
        return;
      }

      const landingFile = resolveStaticFile(landingDist, pathname === '/' ? '/index.html' : pathname);
      if (landingFile) {
        const isLandingIndex = resolve(landingFile) === resolve(landingDist, 'index.html');
        serveFile(req, res, landingFile, 200, {
          injectAdminLink: landingAdminLinkEnabled && isLandingIndex,
        });
        return;
      }

      const hasExtension = extname(pathname).length > 0;
      if (hasExtension) {
        sendText(res, 404, 'Not Found');
        return;
      }

      const landingIndex = join(landingDist, 'index.html');
      if (existsSync(landingIndex)) {
        serveFile(req, res, landingIndex, 200, { injectAdminLink: landingAdminLinkEnabled });
        return;
      }

      sendText(res, 503, 'Landing build not available');
    } catch {
      if (!res.headersSent) sendText(res, 500, 'Internal Server Error');
      else res.end();
    }
  });
}

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
  const server = createAppServer();
  server.listen(DEFAULT_PORT, '0.0.0.0', () => {
    console.log(`VendorSaathi web server listening on http://0.0.0.0:${DEFAULT_PORT}`);
    console.log(`Proxying /api/v1/* to ${API_PROXY_TARGET}`);
  });
}
