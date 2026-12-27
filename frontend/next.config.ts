import type { NextConfig } from "next";
const backend = process.env.EMIS_BACKEND_URL || "http://127.0.0.1:8081";
const nextConfig: NextConfig = {
  async rewrites() { return [{ source: "/api/v1/:path*", destination: `${backend}/api/v1/:path*` }, { source: "/qr", destination: `${backend}/qr` }]; },
  async headers() { return [{ source: "/:path*", headers: [{key:"Cache-Control",value:"no-store"},{key:"Referrer-Policy",value:"no-referrer"},{key:"X-Robots-Tag",value:"noindex, nofollow"},{key:"X-Content-Type-Options",value:"nosniff"}] }]; },
};
export default nextConfig;
