import type { Metadata } from "next";
import { GeistSans } from "geist/font/sans";
import "./globals.css";

export const metadata: Metadata = {
  title: "Histórico de Transações",
  description: "Desafio Convem",
};

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  return (
    <html lang="en" className={GeistSans.className}>
      <head>
        <script src="https://cdn.tailwindcss.com"></script>
      </head>
      
      <body>
        {children}
      </body>
    </html>
  );
}