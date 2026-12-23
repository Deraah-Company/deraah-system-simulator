import { defineConfig } from 'vite';
import react from '@vitejs/plugin-react';

// In production the Go backend serves dist/ and /api on the same origin.
// The proxy below is only for `npm run dev` against a local backend.
export default defineConfig({
  plugins: [react()],
  server: {
    port: 5173,
    proxy: {
      '/api': 'http://localhost:8080',
    },
  },
});
