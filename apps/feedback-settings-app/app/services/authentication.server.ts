import { authenticate } from '@oolio-group/sso-sdk';
import { Params, redirect } from 'react-router';
import { SSO_LOGOUT_URL, USERINFO_SERVICE_HOST } from '~/config/config.server';

export const processAuth = async (req: Request, params: Params) => {
  const { user, redirect: redirectUrl } = await authenticate(
    req,
    USERINFO_SERVICE_HOST,
  );

  if (redirectUrl && process.env.NODE_ENV !== 'development') {
    throw redirect(SSO_LOGOUT_URL || redirectUrl);
  }

  const orgParam = new URL(req.url).searchParams.get('orgId');
  const activeOrgId = params.orgId as string;
  const targetOrgId = orgParam || activeOrgId;

  // take the org that matches param or fallback to first one
  const org =
    user?.organizations.find(org => org.id === targetOrgId) ||
    user?.organizations[0];
  if (!org) {
    throw new Error('Organization not found');
  }

  return { user: user!, org };
};
