import type { NextConfig } from "next";

const nextConfig: NextConfig = {
  // Self-contained server build, used by the Docker image.
  output: "standalone",
  cacheComponents: true,
  partialPrefetching: true,
  experimental: {
    // Brand files go up to 25 MB and travel through Server Actions, which
    // also pass the proxy. The extra megabyte covers the multipart overhead.
    serverActions: { bodySizeLimit: "26mb" },
    proxyClientMaxBodySize: "26mb",
  },
  turbopack: {
    rules: {
      "*.css": {
        loaders: ["@tailwindcss/turbopack"],
        as: "*.css",
      },
    },
  },
};

export default nextConfig;
