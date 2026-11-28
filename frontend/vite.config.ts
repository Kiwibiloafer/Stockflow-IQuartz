import { STATUS_CODES, type IncomingMessage, type ServerResponse } from "node:http";
import { defineConfig, type Plugin } from "vite";
import react from "@vitejs/plugin-react";

const apiTarget = process.env.VITE_API_TARGET ?? "http://localhost:8080";
const logAllAssets = process.env.VITE_LOG_ASSETS === "1";

type ConnectRequest = IncomingMessage & { originalUrl?: string };

function isInternalDevAsset(url: string): boolean {
  return (
    url.startsWith("/@") ||
    url.startsWith("/node_modules/") ||
    url.startsWith("/src/") ||
    url.startsWith("/__vite")
  );
}

function attachRequestLogger(
  middlewares: {
    use: (fn: (req: ConnectRequest, res: ServerResponse, next: () => void) => void) => void;
  },
  mode: "dev" | "preview"
) {
  middlewares.use((req, res, next) => {
    const start = performance.now();
    const method = req.method ?? "GET";
    const url = req.originalUrl ?? req.url ?? "/";

    res.on("finish", () => {
      const status = res.statusCode;
      if (!logAllAssets && status < 400 && isInternalDevAsset(url)) {
        return;
      }

      const durationMs = Math.round(performance.now() - start);
      const statusText = STATUS_CODES[status] ?? "";
      const timestamp = new Date().toISOString();
      const level = status >= 500 ? "ERROR" : status >= 400 ? "WARN" : "INFO";
      const targetTag = url.startsWith("/api") ? "proxy->api" : mode;

      console.log(
        `[${timestamp}] level=${level} server=frontend(${targetTag}) method=${method} url=${url} status=${status} status_text="${statusText}" duration_ms=${durationMs}`
      );
    });

    next();
  });
}

function requestLoggerPlugin(): Plugin {
  return {
    name: "stockflow-request-logger",
    configureServer(server) {
      attachRequestLogger(server.middlewares, "dev");
    },
    configurePreviewServer(server) {
      attachRequestLogger(server.middlewares, "preview");
    },
  };
}

export default defineConfig({
  plugins: [react(), requestLoggerPlugin()],
  server: {
    port: 5173,
    proxy: {
      "/api": {
        target: apiTarget,
        changeOrigin: true,
        configure(proxy) {
          proxy.on("error", (err, req) => {
            const timestamp = new Date().toISOString();
            const method = req.method ?? "GET";
            const url = req.url ?? "/";
            console.error(
              `[${timestamp}] level=ERROR server=frontend(proxy->api) method=${method} url=${url} status=502 error="${err.message}"`
            );
          });
        },
      },
    },
  },
});
