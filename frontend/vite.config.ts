import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";
import tailwind from "@tailwindcss/vite";
export default defineConfig({
  plugins: [react(), tailwind()],
  build: {
    rolldownOptions: {
      output: {
        codeSplitting: {
          groups: [
            {
              name: "charts",
              test: /node_modules[\\/](recharts|d3-|victory-|decimal.js)/,
            },
            { name: "network", test: /node_modules[\\/]@xyflow/ },
            {
              name: "react",
              test: /node_modules[\\/](react-dom|react-router|scheduler)/,
            },
          ],
        },
      },
    },
  },
  server: { host: "127.0.0.1" },
});
