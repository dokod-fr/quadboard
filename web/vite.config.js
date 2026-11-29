import { defineConfig } from 'vite'
import { svelte } from '@sveltejs/vite-plugin-svelte'

export default defineConfig({
  plugins: [svelte()],
  build: {
    target: 'esnext',
    cssMinify: 'lightningcss',
    // Dedicated directory, emptied on each build so that old hashed files do not pile up.
    // web/public/.gitkeep is copied back into it to keep it in Git (go:embed needs it).
    outDir: '../internal/http/view/dist',
    emptyOutDir: true,
    rollupOptions: {
      output: {
        // Hashed names: the server caches /assets/js and /assets/css as immutable
        entryFileNames: 'assets/js/app-[hash].js',
        // Lucide icons are loaded on demand, one hashed chunk each
        chunkFileNames: 'assets/js/chunks/[name]-[hash].js',
        assetFileNames: 'assets/[ext]/[name]-[hash][extname]'
      }
    }
  },
  server: {
    proxy: {
      '/api': 'http://localhost:8080'
    }
  }
});
