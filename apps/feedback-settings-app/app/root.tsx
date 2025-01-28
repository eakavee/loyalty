import {
  Links,
  Meta,
  Outlet,
  Scripts,
  ScrollRestoration,
  useLoaderData,
} from '@remix-run/react';
import type { LinksFunction, LoaderFunctionArgs } from '@remix-run/node';
import { json } from '@remix-run/node';
import '@oolio-group/design-ui-react/index.css';
import '@oolio-group/design-ui-react/style.css';
import { processAuth } from './services/authentication.server';
import { getToast } from 'remix-toast';
import Toaster from './components/Toaster/Toaster';

export const links: LinksFunction = () => [
  { rel: 'preconnect', href: 'https://rsms.me/' },
  { rel: 'stylesheet', href: 'https://rsms.me/inter/inter.css' },
];

export const loader = async ({ request, params }: LoaderFunctionArgs) => {
  const { org } = await processAuth(request, params);
  const { toast, headers } = await getToast(request);
  return json({ org, toast }, { headers });
};

function Layout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en">
      <head>
        <meta charSet="utf-8" />
        <meta
          name="description"
          content="Gather smart and insightful feedback from your customers."
        />
        <meta name="viewport" content="width=device-width, initial-scale=1" />
        <Meta />
        <Links />
      </head>
      <body>
        {children}
        <ScrollRestoration />
        <Scripts />
      </body>
    </html>
  );
}

export default function App() {
  const { toast } = useLoaderData<typeof loader>();
  return (
    <Layout>
      <Outlet />
      <Toaster toastMessage={toast} />
    </Layout>
  );
}
