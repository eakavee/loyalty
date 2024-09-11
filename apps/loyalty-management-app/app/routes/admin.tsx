import { Navigation } from '@oolio-group/design-ui-react';
import { type LoaderFunctionArgs, redirect } from '@remix-run/node';
import {
  Outlet,
  ShouldRevalidateFunction,
  useLoaderData,
  useLocation,
  useNavigate,
} from '@remix-run/react';
import { useState } from 'react';
import { NavLink } from '~/components/NavLink/NavLink';
import { SSO_LOGOUT_URL } from '~/config/config.server';
import { processAuth } from '~/services/authentication.server';
import { getLocationsFromOOM } from '~/services/oom/locations.server';
import { getProductFromOrg } from '~/services/oom/products.server';
import { getLoyaltyProgram } from '~/services/program.server';
import styles from '~/styles/admin.root.module.css';

export { ErrorBoundary } from '~/components/ErrorBoundary/ErrorBoundary';

export const shouldRevalidate: ShouldRevalidateFunction = ({
  currentUrl,
  nextUrl,
}) => {
  // reload when navigating away from the program settings route
  return (
    currentUrl.pathname.startsWith('/admin/program') &&
    !nextUrl.pathname.startsWith('/admin/program')
  );
};

export const loader = async ({ request }: LoaderFunctionArgs) => {
  const url = new URL(request.url);
  if (url.pathname.match(/^\/admin\/?$/)) {
    // redirect to program settings page if user is entering "/admin" route
    throw redirect('/admin/program');
  }

  const { user, org } = await processAuth(request);
  const locations = await getLocationsFromOOM(org.id);
  const products = await getProductFromOrg(org.id);
  const program = await getLoyaltyProgram(org.id);
  return {
    pathname: url.pathname,
    user,
    org,
    locations: locations ? locations.data : [],
    products: products ? products.data : [],
    program: program,
    logoutUrl: SSO_LOGOUT_URL!,
  };
};

export default function Admin() {
  const { user, org, pathname, logoutUrl } = useLoaderData<typeof loader>();
  const activePath =
    typeof window !== 'undefined' ? window.location.pathname : pathname;
  const location = useLocation();
  const navigate = useNavigate();
  const [activeOrg, setActiveOrg] = useState(org);

  const onOrgSwitch = (id: string | number) => {
    navigate({
      pathname: location.pathname,
      search: `?orgId=${id}`,
    });
    const activeOrg = user.organizations.find(org => org.id === id);
    if (activeOrg) {
      setActiveOrg(activeOrg);
    }
  };

  const onPressLogout = () => {
    window.location.href = logoutUrl;
  };

  return (
    <main data-test-id="main" className={styles.main}>
      <Navigation
        user={{
          org: activeOrg.name,
          email: user.email,
        }}
        currentPath={activePath}
        links={[
          {
            id: 'rewards',
            icon: 'star',
            title: 'Rewards',
            links: [
              {
                id: 'rewards',
                title: 'Rewards',
                route: '/admin/rewards',
              },
            ],
          },
          {
            id: 'reward-rule',
            icon: 'check-circle',
            title: 'Earning Rules',
            links: [
              {
                id: 'earning-rule',
                title: 'Earning Rules',
                route: '/admin/earning-rules',
              },
            ],
          },
          {
            id: 'program',
            icon: 'setting',
            title: 'Program',
            links: [
              {
                id: 'program',
                title: 'Program Settings',
                route: '/admin/program',
              },
            ],
          },
        ]}
        linkComponent={NavLink}
        switcher={{
          options: user.organizations.map(org => ({
            label: org.name,
            value: org.id,
          })),
          onSelectOption: onOrgSwitch,
          selectedOption: activeOrg.id,
        }}
        onPressLogout={onPressLogout}
      />
      <Outlet />
    </main>
  );
}
