import type { NextConfig } from "next";

const nextConfig: NextConfig = {
  images: {
    remotePatterns: [
      {
        protocol: "https",
        hostname: "i.ytimg.com",
        port: "",
        pathname: "/**",
      },
    ],
  },
  async rewrites() {
    return [
      {
        source: "/api/:path*",
        destination: "http://192.168.0.44:8080/api/:path*",
      },
      {
        source: "/ws",
        destination: "http://192.168.0.44:8080/ws",
      },
    ];
  },
};

export default nextConfig;
