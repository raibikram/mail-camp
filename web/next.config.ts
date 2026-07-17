import type { NextConfig } from "next";

const nextConfig: NextConfig = {
  reactCompiler: true,
  // Required for the Docker multi-stage build (copies .next/standalone)
  output: "standalone",
};

export default nextConfig;
