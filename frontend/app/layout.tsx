import type { Metadata } from "next";
import "./globals.css";

export const metadata: Metadata = {
  title: "applybot — AI iş başvuru asistanı",
  description: "CV'ni yükle, rolü seç, dünya çapında iş ilanı topla, AI ile özel cover letter üret, onayla, gönder.",
};

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="tr">
      <body>{children}</body>
    </html>
  );
}
