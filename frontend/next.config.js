// The demo is a static site that needs no server. DEMO_BASE_PATH is the folder it is served from.
const demo = process.env.NEXT_PUBLIC_DEMO === '1';
const basePath = demo ? process.env.DEMO_BASE_PATH || '' : '';

/** @type {import('next').NextConfig} */
const nextConfig = {
  reactStrictMode: true,
  ...(demo && {
    output: 'export',
    trailingSlash: true,
    basePath,
    distDir: 'dist-demo',
    env: { NEXT_PUBLIC_BASE_PATH: basePath },
  }),
};

module.exports = nextConfig;
