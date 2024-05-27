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

  //FIXME: defaulting the org to the first one in the list, this has to be fixed when there is an reliable way to get the POS org
  const org = user?.organizations[0];
  if (!org) {
    throw new Error('Organization not found');
  }

  return { user, org };
};
