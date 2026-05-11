/** @type {import('next').NextConfig} */
const nextConfig = {
  reactStrictMode: true,
  // Backend URL + Sonic RPC are wired via NEXT_PUBLIC_* env vars; see README.
  // No image domains needed for v1.
};
module.exports = nextConfig;
