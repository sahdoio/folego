import type { NextConfig } from "next";

// The Go API (spec 002). The browser only talks to this app; /api/* is proxied,
// so the session cookie stays first-party and the API needs no CORS.
const apiURL = process.env.API_URL ?? "http://localhost:8090";

const nextConfig: NextConfig = {
  cacheComponents: true,
  partialPrefetching: true,
  async rewrites() {
    return [{ source: "/api/:path*", destination: `${apiURL}/api/:path*` }];
  },
};

export default nextConfig;
