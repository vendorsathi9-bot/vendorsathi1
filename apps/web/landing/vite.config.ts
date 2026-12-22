import { cpSync } from 'node:fs';
import { basename } from 'node:path';
import { fileURLToPath } from 'node:url';
import { defineConfig, loadEnv } from 'vite';
import react from '@vitejs/plugin-react';

export default defineConfig(({ mode }) => {
  const site = loadEnv(mode, '.', 'VITE_').VITE_SITE_URL?.trim();
  let canonical: string | undefined;
  if (site) {
    let url: URL;
    try {
      url = new URL(site);
    } catch {
      throw new Error('VITE_SITE_URL must be the public HTTPS site origin.');
    }
    if (url.protocol !== 'https:' || url.username || url.password ||
        url.pathname !== '/' || url.search || url.hash) {
      throw new Error('VITE_SITE_URL must be the public HTTPS site origin.');
    }
    canonical = url.origin;
  }
  return {
  plugins: [react(), {
    name: 'production-site-assets',
    apply: 'build',
    transformIndexHtml(html) {
      if (!canonical) return html;
      return {
        html: html.replaceAll('content="/og-image.png"', `content="${canonical}/og-image.png"`),
        tags: [
          { tag: 'link', attrs: { rel: 'canonical', href: `${canonical}/` }, injectTo: 'head' },
          { tag: 'meta', attrs: { property: 'og:url', content: `${canonical}/` }, injectTo: 'head' },
        ],
      };
    },
    writeBundle(options) {
      if (!options.dir) return;
      cpSync(fileURLToPath(new URL('./public', import.meta.url)), options.dir, {
        recursive: true,
        filter: (source: string) => basename(source) !== 'downloads',
      });
    },
  }],
  server: {
    port: 4173,
  },
  preview: {
    port: 4173,
  },
  build: {
    target: 'es2020',
    cssCodeSplit: true,
    sourcemap: false,
    copyPublicDir: false,
  },
  };
});
