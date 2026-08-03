/** @type {import('next').NextConfig} */
const nextConfig = {
  output: "standalone",
  async rewrites() {
    return [
      {
        source: "/api/v1/:path*",
        destination: `${process.env.TRUSTLAYER_API_URL || "http://localhost:8080"}/v1/:path*`,
      },
      {
        source: "/api/ml/:path*",
        destination: `${process.env.TRUSTLAYER_ML_URL || "http://localhost:8001"}/ml/:path*`,
      },
    ];
  },
};

module.exports = nextConfig;
