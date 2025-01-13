/* eslint-disable @next/next/no-page-custom-font */
import '@oolio-group/design-ui-react/index.css';
import '@oolio-group/design-ui-react/style.css';
import type { Viewport } from 'next';
// import { PublicEnvScript } from 'next-runtime-env';

export const metadata = {
  title: 'Oolio Feedback',
  description: 'Provide feedback on your experience at the venue',
};

export const viewport: Viewport = {
  width: 'device-width',
  initialScale: 1,
  maximumScale: 1,
  userScalable: false,
};

export default function RootLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return (
    <html lang="en">
      <head>
        <meta charSet="utf-8" />
        <meta name="robots" content="noindex" />
        <link rel="shortcut icon" href="/favicon.ico" />
        <link
          href="https://fonts.googleapis.com/css2?family=Inter:wght@400;500;600;700&display=swap"
          rel="stylesheet"
        />
        <meta
          name="description"
          content="Gather smart and insightful feedback from your customers."
        />
        <link rel="preconnect" href="https://rsms.me/" />
        <link rel="stylesheet" href="https://rsms.me/inter/inter.css" />
        {/* <PublicEnvScript /> */}
      </head>
      <body>{children}</body>
    </html>
  );
}
