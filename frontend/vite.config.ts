import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";

function normalizeAssetBase(value?: string) {
  if (!value) {
    return "/";
  }
  const trimmedValue = value.replace(/\/+$/, "");
  const baseValue = trimmedValue.endsWith("/assets")
    ? trimmedValue.slice(0, -"/assets".length) || "/"
    : trimmedValue;
  return `${baseValue.replace(/\/+$/, "")}/`;
}

function isLocaleChunk(facadeModuleId?: string | null) {
  if (!facadeModuleId) {
    return false;
  }
  const normalized = facadeModuleId.replace(/\\/g, "/");
  return (
    normalized.includes("/src/i18n/locales/") ||
    normalized.includes("/src/pages/developer/remote-locales/") ||
    normalized.includes("/node_modules/antd/es/locale/") ||
    normalized.includes("/node_modules/dayjs/locale/")
  );
}

export default defineConfig(({ command }) => ({
  base: command === "build" ? normalizeAssetBase(process.env.ASSET_CDN_BASE) : "/",
  plugins: [react()],
  build: {
    rollupOptions: {
      output: {
        chunkFileNames(chunkInfo) {
          if (isLocaleChunk(chunkInfo.facadeModuleId)) {
            return "assets/languages-[name].[hash].chunk.js";
          }
          return "assets/[name]-[hash].js";
        },
        manualChunks(id) {
          const normalized = id.replace(/\\/g, "/");
          if (!normalized.includes("/node_modules/")) {
            return undefined;
          }
          if (
            normalized.includes("/node_modules/antd/es/locale/") ||
            normalized.includes("/node_modules/dayjs/locale/")
          ) {
            return undefined;
          }
          if (
            normalized.includes("/node_modules/react/") ||
            normalized.includes("/node_modules/react-dom/") ||
            normalized.includes("/node_modules/scheduler/") ||
            normalized.includes("/node_modules/react-router/") ||
            normalized.includes("/node_modules/react-router-dom/")
          ) {
            return "vendor-react";
          }
          if (
            normalized.includes("/node_modules/i18next/") ||
            normalized.includes("/node_modules/react-i18next/")
          ) {
            return "vendor-i18n";
          }
          return undefined;
        },
      },
    },
  },
  server: {
    port: 5173,
  },
}));
