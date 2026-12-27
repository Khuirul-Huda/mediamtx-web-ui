// VitePress site for mtx-ui. Build: npm run docs:build (output in docs/.vitepress/dist).
import { defineConfig } from 'vitepress';

const REPO = 'https://github.com/Khuirul-Huda/mediamtx-web-ui';

export default defineConfig({
  title: 'mtx-ui',
  description: 'A secure web UI for MediaMTX, in one binary.',
  // Served from GitHub Pages under the repository name.
  base: '/mediamtx-web-ui/',
  cleanUrls: true,
  lastUpdated: true,
  themeConfig: {
    nav: [
      { text: 'Guide', link: '/guide/getting-started' },
      { text: 'API', link: '/API' },
      { text: 'Releases', link: `${REPO}/releases` },
    ],
    sidebar: [
      {
        text: 'Guide',
        items: [
          { text: 'Getting started', link: '/guide/getting-started' },
          { text: 'Docker', link: '/guide/docker' },
          { text: 'Connect MediaMTX', link: '/guide/connect-mediamtx' },
          { text: 'Existing MediaMTX settings', link: '/guide/existing-config' },
          { text: 'Kiosk', link: '/guide/kiosk' },
          { text: 'Codecs that work', link: '/guide/codecs' },
          { text: 'MediaMTX versions', link: '/guide/compatibility' },
          { text: 'Users and streaming passwords', link: '/guide/users' },
          { text: 'Monitoring and the Activity page', link: '/guide/monitoring' },
          { text: 'Notifications', link: '/guide/notifications' },
          { text: 'HTTPS', link: '/guide/https' },
          { text: 'Encrypted secrets', link: '/guide/encryption' },
          { text: 'All options', link: '/guide/options' },
          { text: 'How it keeps you safe', link: '/guide/security' },
        ],
      },
      {
        text: 'Reference',
        items: [{ text: 'HTTP API', link: '/API' }],
      },
      {
        text: 'Contributing',
        items: [
          { text: 'Build and test', link: '/contributing/development' },
          { text: 'Classic playlist', link: '/classic' },
          { text: 'Classic playlist architecture', link: '/ARCHITECTURE' },
        ],
      },
    ],
    socialLinks: [{ icon: 'github', link: REPO }],
    editLink: { pattern: `${REPO}/edit/main/docs/:path` },
    search: { provider: 'local' },
    footer: { message: 'Released under the AGPL-3.0 license.' },
  },
});
