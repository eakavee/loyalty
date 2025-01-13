/** @type {import('next').NextConfig} */
const nextConfig = {
  transpilePackages: ['@oolio-group/design-common'],
  reactStrictMode: true,
  images: {
    unoptimized: true,
    remotePatterns: [
      {
        protocol: 'https',
        hostname: '**',
      },
    ],
  },
  
};

export default nextConfig;
