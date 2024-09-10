import { authenticate } from '@oolio-group/sso-sdk';
import { redirect } from '@remix-run/node';
import { SSO_LOGOUT_URL, USERINFO_SERVICE_HOST } from '~/config/config.server';

export const processAuth = async (req: Request) => {
  const { user, redirect: redirectUrl } = await authenticate(
    req,
    USERINFO_SERVICE_HOST,
  );

  if (redirectUrl && process.env.NODE_ENV !== 'development') {
    throw redirect(SSO_LOGOUT_URL || redirectUrl);
  }

  const orgParam = new URL(req.url).searchParams.get('orgId');
  // take the org that matches param or fallback to first one
  const org =
    user?.organizations.find(org => org.id === orgParam) ||
    user?.organizations[0];
  if (!org) {
    throw new Error('Organization not found');
  }

  return { user: user!, org };
};
