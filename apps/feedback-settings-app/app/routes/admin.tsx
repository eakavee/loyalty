import { LoaderFunctionArgs } from '@remix-run/node';
import { SSO_LOGOUT_URL } from '~/config.server';
import { processAuth } from '~/services/authentication.server';

export const loader = async ({ request }: LoaderFunctionArgs) => {
  const { user, org } = await processAuth(request);
  return {
    user,
    org,
    logoutUrl: SSO_LOGOUT_URL!,
  };
};
