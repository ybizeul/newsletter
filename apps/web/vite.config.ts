import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";
import mkcert from 'vite-plugin-mkcert'
import path from "path";

export default defineConfig({
  plugins: [react(), mkcert()],
  resolve: {
    alias: {
      "@": path.resolve(import.meta.dirname, "src")
    }
  },
  build: {
    outDir: "../api/internal/webui/dist",
    emptyOutDir: true,
    rolldownOptions: {
      output: {
        codeSplitting: {
          groups: [
            {
              name: "vendor-react",
              test: /node_modules[\\/](react|react-dom|react-router-dom)[\\/]/,
            },
            {
              name: "vendor-mantine",
              test: /node_modules[\\/]@mantine[\\/](core|hooks|dates)[\\/]/,
            },
            {
              name: "vendor-tiptap",
              test: /node_modules[\\/]@tiptap[\\/]/,
            },
          ],
        },
      },
    },
  },
  server: {
    host: "0.0.0.0",
    port: 5173,
    https: {},
    proxy: {
      "/callback": {
        target: "http://localhost:8080",
        headers: { "X-Forwarded-Proto": "https" }
      },
      "/api": {
        target: "http://localhost:8080",
        headers: { "X-Forwarded-Proto": "https" }
      },
      "/view": {
        target: "http://localhost:8080",
        headers: { "X-Forwarded-Proto": "https" }
      },
      "/t": {
        target: "http://localhost:8080",
        headers: { "X-Forwarded-Proto": "https" }
      }
    }
  }
});
