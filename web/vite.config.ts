import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";

// In development, Vite serves the page and forwards /api calls to the Go server.
export default defineConfig({
  plugins: [react()],
  server: { proxy: { "/api": "http://localhost:8080" } },
});
