import { Links, Meta, Outlet, Scripts, ScrollRestoration } from 'react-router';
import '@oolio-group/design-ui-react/global.css';
import '@oolio-group/design-ui-react/components.css';
import { ThemeProvider } from '@oolio-group/design-ui-react';
import { ExportProvider } from './contexts/ExportContext';

export function Layout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en">
      <head>
        <meta charSet="utf-8" />
        <meta name="viewport" content="width=device-width, initial-scale=1" />
        <link rel="preconnect" href="https://fonts.googleapis.com" />
        <link rel="preconnect" href="https://fonts.gstatic.com" />
        <link
          href="https://fonts.googleapis.com/css2?family=Inter:wght@100..900&display=swap"
          rel="stylesheet"
        />
        <Meta />
        <Links />
      </head>
      <body>
        <ThemeProvider>
          <ExportProvider>{children}</ExportProvider>
        </ThemeProvider>
        <ScrollRestoration />
        <Scripts />
      </body>
    </html>
  );
}

export default function App() {
  return <Outlet />;
}
