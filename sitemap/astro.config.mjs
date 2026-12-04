import { defineConfig } from 'astro/config';
import tailwindcss from '@tailwindcss/vite';

// Static site, published to GitHub Pages at macdoc.space (.github/workflows/site.yml).
export default defineConfig({
  site: 'https://macdoc.space',
  vite: { plugins: [tailwindcss()] },
});
