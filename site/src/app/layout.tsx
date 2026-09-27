import type { Metadata } from "next";
import Script from "next/script";
import { IBM_Plex_Mono, Manrope, Syne } from "next/font/google";
import "./globals.css";

const sans = Manrope({
  subsets: ["latin"],
  variable: "--font-sans",
});

const display = Syne({
  subsets: ["latin"],
  variable: "--font-display",
  weight: ["500", "600", "700"],
});

const mono = IBM_Plex_Mono({
  subsets: ["latin"],
  variable: "--font-mono",
  weight: ["400", "500"],
});

export const metadata: Metadata = {
  title: "TrustLayer — Are you human",
  description:
    "Are-you-human security for any company with a website. Join the waitlist for bots, deepfake cues, and voice on the pages you own.",
};

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en" className={`${sans.variable} ${display.variable} ${mono.variable}`} suppressHydrationWarning>
      <body className="min-h-screen font-sans text-ink antialiased">
        <Script id="trustlayer-boot" strategy="beforeInteractive">
          {`try{if(localStorage.getItem("trustlayer.theme")==="dark")document.documentElement.dataset.theme="dark";if(sessionStorage.getItem("trustlayer.gate")==="1")document.documentElement.dataset.gate="passed"}catch(e){}`}
        </Script>
        {children}
      </body>
    </html>
  );
}
