import type { Metadata } from "next";
import { Plus_Jakarta_Sans, Playfair_Display } from "next/font/google";
import "./globals.css";
import { AuthProvider, type GeneralSettings } from "@/context/AuthContext";
import { ToastProvider } from "@/context/ToastContext";

const sansFont = Plus_Jakarta_Sans({
  subsets: ["latin"],
  weight: ["400", "500", "600", "700", "800"],
  variable: "--font-sans",
  display: "swap",
});

const serifFont = Playfair_Display({
  subsets: ["latin"],
  weight: ["500", "600", "700"],
  style: ["normal", "italic"],
  variable: "--font-serif",
  display: "swap",
});

interface PublicBootstrap {
  general?: GeneralSettings;
  website_cms?: Record<string, unknown>;
}

async function fetchPublicBootstrap(): Promise<PublicBootstrap> {
  const apiBase =
    process.env.INTERNAL_API_URL ||
    process.env.NEXT_PUBLIC_API_URL ||
    "http://127.0.0.1:8080";
  try {
    const res = await fetch(`${apiBase}/api/settings/public`, {
      cache: "no-store",
      signal: AbortSignal.timeout(1500),
    });
    if (!res.ok) return {};
    const json = (await res.json()) as { data?: PublicBootstrap };
    return json?.data || {};
  } catch {
    return {};
  }
}

export const dynamic = "force-dynamic";

export async function generateMetadata(): Promise<Metadata> {
  const boot = await fetchPublicBootstrap();
  const brand = boot.general?.company_name || "Const PMS";
  return {
    title: `${brand} — Architectural Finishing & Turnkey Project Management`,
    description:
      "Turnkey architectural interior finishing, itemized BOQ estimating, and live client project delivery platform.",
  };
}

export default async function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  const boot = await fetchPublicBootstrap();
  const initialColor = boot.general?.theme_color || "#2563eb";
  const initialSecondaryColor = boot.general?.secondary_color || "#c59b43";

  return (
    <html
      lang="en"
      className={`${sansFont.variable} ${serifFont.variable}`}
      style={
        {
          "--theme-color": initialColor,
          "--secondary-color": initialSecondaryColor,
        } as React.CSSProperties
      }
      suppressHydrationWarning
    >
      <head>
        <script
          dangerouslySetInnerHTML={{
            __html: `try{var t=localStorage.getItem('pms_theme');if(t==='dark'||(!t&&window.matchMedia('(prefers-color-scheme: dark)').matches)){document.documentElement.classList.add('dark');}var c=localStorage.getItem('pms_theme_color');if(c&&!document.documentElement.style.getPropertyValue('--theme-color')){document.documentElement.style.setProperty('--theme-color',c);}var sc=localStorage.getItem('pms_secondary_color');if(sc&&!document.documentElement.style.getPropertyValue('--secondary-color')){document.documentElement.style.setProperty('--secondary-color',sc);}}catch(e){}`,
          }}
        />
      </head>
      <body className="font-sans">
        <AuthProvider
          initialGeneral={boot.general}
          initialWebsiteCms={boot.website_cms}
        >
          <ToastProvider>{children}</ToastProvider>
        </AuthProvider>
      </body>
    </html>
  );
}
