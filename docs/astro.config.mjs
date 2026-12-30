import { defineConfig } from 'astro/config';
import starlight from '@astrojs/starlight';
import starlightOpenAPI, { openAPISidebarGroups } from 'starlight-openapi';

export default defineConfig({
  base: '/docs',
  trailingSlash: 'always',
  integrations: [
    starlight({
      title: 'PidanChat',
      plugins: [
        starlightOpenAPI([{
          base: 'reference',
          schema: './public/openapi.json',
          sidebar: { operations: { badges: true } },
        }]),
      ],
      sidebar: [
        { label: 'Guides', items: ['index', 'deployment', 'database'] },
        { label: 'Development', items: ['architecture', 'authorization', 'realtime', 'api'] },
        ...openAPISidebarGroups,
      ],
    }),
  ],
});
