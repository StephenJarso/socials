const path = require('path')

/** @type {import('next').NextConfig} */
const nextConfig = {
  reactStrictMode: true,
  output: 'standalone',
  devIndicators: false,
  images: {
    remotePatterns: [
      {
        protocol: 'https',
        hostname: '**',
      },
    ],
  },
  experimental: {
    serverActions: {
      bodySizeLimit: '2mb',
    },
  },
  turbopack: {
    root: __dirname,
    resolveAlias: {
      // Turbopack requires explicit glob-style mapping for wildcard aliases.
      // A plain '@' key only matches the literal string '@', not '@/foo/bar'.
      // The correct form maps '@/*' to the array of possible expansions.
      '@/*': ['./src/*'],
    },
  },
  webpack: (config) => {
    config.resolve.alias['@'] = path.resolve(__dirname, 'src')
    return config
  },
  async rewrites() {
    return [
      {
        source: '/api/:path*',
        destination: process.env.BACKEND_API_URL
          ? `${process.env.BACKEND_API_URL}/:path*`
          : process.env.NEXT_PUBLIC_API_BASE_URL
            ? `${process.env.NEXT_PUBLIC_API_BASE_URL}/:path*`
            : 'http://localhost:8080/api/:path*',
      },
    ]
  },
}

module.exports = nextConfig