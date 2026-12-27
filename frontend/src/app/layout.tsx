import type { Metadata } from "next";
import "./globals.css";
export const metadata: Metadata = { title:"EMIS | Privacy-aware emergency information", description:"Synthetic-data university prototype", robots:{index:false,follow:false} };
export default function RootLayout({children}:{children:React.ReactNode}) { return <html lang="en"><body>{children}</body></html>; }
