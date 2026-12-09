import type { Metadata } from "next";
import "./globals.css";

export const metadata: Metadata = {
  title: "Controle financeiro",
  description: "Gestão financeira local para CPF e CNPJ",
};

export default function RootLayout({ children }: Readonly<{ children: React.ReactNode }>) {
  return (
    <html lang="pt-BR">
      <body>{children}</body>
    </html>
  );
}
