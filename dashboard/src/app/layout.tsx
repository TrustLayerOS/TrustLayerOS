import type { Metadata } from "next";
import "./globals.css";
import { AuthProvider } from "@/components/auth/AuthProvider";

export const metadata: Metadata = {
  title: "TrustLayer",
  description: "Trust infrastructure for the AI-native internet",
};

export default function RootLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return (
    <html lang="en" className="dark">
      <body className="min-h-screen bg-[#0a0a0b] text-[#fafafa] antialiased">
        <AuthProvider>{children}</AuthProvider>
      </body>
    </html>
  );
}
