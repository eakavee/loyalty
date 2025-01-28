import { LoaderFunctionArgs, redirect } from '@remix-run/node';
import { SSO_LOGOUT_URL } from '~/config.server';
import { processAuth } from '~/services/authentication.server';

export const loader = async ({ request, params }: LoaderFunctionArgs) => {
  const { org } = await processAuth(request, params);
  if (!org) {
    return redirect(SSO_LOGOUT_URL);
  }
  return redirect(`/${org.id}/home`);
};
