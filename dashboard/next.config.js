/** @type {import('next').NextConfig} */
const nextConfig = {
  output: "standalone",
  // /api/v1 and /api/ml are proxied by route handlers so TRUSTLAYER_*_URL
  // is read at request time. next.config rewrites are frozen at build time
  // and would keep pointing at localhost inside the dashboard container.
};

module.exports = nextConfig;
