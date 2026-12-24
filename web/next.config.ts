import type { NextConfig } from "next";

const nextConfig: NextConfig = {
  // Self-contained server build, used by the Docker image.
  output: "standalone",
  async headers() {
    // These addresses let in whoever has them: a customer's card and the link
    // of a team's phone. They must not reach other sites or a search engine.
    return ["/card/:path*", "/scan/:path*"].map((source) => ({
      source,
      headers: [
        { key: "Referrer-Policy", value: "no-referrer" },
        { key: "X-Robots-Tag", value: "noindex, nofollow" },
      ],
    }));
  },
  cacheComponents: true,
  partialPrefetching: true,
  experimental: {
    // Brand files go up to 100 MB and travel through Server Actions, which
    // also pass the proxy. The extra megabyte covers the multipart overhead.
    serverActions: { bodySizeLimit: "101mb" },
    proxyClientMaxBodySize: "101mb",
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
