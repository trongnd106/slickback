import { defineConfig, loadEnv } from 'vite';
import react from '@vitejs/plugin-react';

export default defineConfig(({ mode }) => {
  // Read app/.env plus real process env vars (process env wins).
  const fileEnv = loadEnv(mode, process.cwd(), '');
  const env = { ...fileEnv, ...process.env };
  // Dev/preview proxy for /api and /downloads → Go service server.
  const apiTarget = env.API_PROXY_TARGET || `http://127.0.0.1:${env.PORT || '8001'}`;
  const devPort = Number(env.DEV_PORT) || 5173;
  const previewPort = Number(env.PREVIEW_PORT) || 4173;
  const proxy = {
    '/api': { target: apiTarget, changeOrigin: true },
    '/downloads': { target: apiTarget, changeOrigin: true },
  };

  return {
    plugins: [react()],
    server: { port: devPort, proxy },
    preview: { port: previewPort, proxy },
  };
});
