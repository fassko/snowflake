import type { Metadata } from "next";
import { Atkinson_Hyperlegible, Source_Serif_4 } from "next/font/google";
import { Providers } from "@/components/providers";
import { Shell } from "@/components/shell";
import "./globals.css";

const ui = Atkinson_Hyperlegible({ subsets: ["latin", "latin-ext"], weight: ["400", "700"], variable: "--font-ui" });
const serif = Source_Serif_4({
  subsets: ["latin", "latin-ext"],
  weight: ["500", "600"],
  display: "swap",
  variable: "--font-serif",
});

const description = "A sealed stake on whether Rīga has snow on Christmas morning.";

export const metadata: Metadata = {
  metadataBase: new URL("https://flareflake.vercel.app"),
  title: "FlareFlake",
  description,
  openGraph: {
    title: "FlareFlake",
    description,
    url: "/",
    siteName: "FlareFlake",
    type: "website",
  },
  twitter: {
    card: "summary",
    title: "FlareFlake",
    description,
  },
};

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en" className={`${ui.variable} ${serif.variable}`}>
      <body>
        <Providers>
          <Shell>{children}</Shell>
        </Providers>
      </body>
    </html>
  );
}
