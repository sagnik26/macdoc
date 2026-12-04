import { defineConfig } from 'astro/config';
import tailwindcss from '@tailwindcss/vite';

// Static site. Set `site` when the production URL is known.
export default defineConfig({
  vite: { plugins: [tailwindcss()] },
});
