import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";
import path from "path";

// https://vite.dev/config/
export default defineConfig({
  plugins: [react()],
  resolve: {
    alias: {
      react: path.resolve(__dirname, "./node_modules/react"),
      "react-dom": path.resolve(__dirname, "./node_modules/react-dom"),
    },
  },
  optimizeDeps: {
    include: ["react", "react-dom"],
  },
  css: {
    preprocessorOptions: {
      scss: {
        // Suprime warnings de depreciação do Sass (vem da lib blip-ds)
        silenceDeprecations: ["import"],
      },
    },
  },
});
