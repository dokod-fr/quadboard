import { defineConfig } from 'vite'
import { svelte } from '@sveltejs/vite-plugin-svelte'

export default defineConfig({
  plugins: [svelte()],
  build: {
    target: 'esnext',
    cssMinify: 'lightningcss',
    outDir: '../internal/http/view',
    emptyOutDir: false,
    rollupOptions: {
      output: {
        entryFileNames: 'assets/js/app.min.js',
        // Lucide icons are loaded on demand, one hashed chunk each
        chunkFileNames: 'assets/js/chunks/[name]-[hash].js',
        assetFileNames: 'assets/css/style.min.css'
      }
    }
  },
  server: {
    proxy: {
      '/api': 'http://localhost:8080'
    }
  }
});