import { LoaderFunctionArgs, redirect } from '@remix-run/node';
import { processAuth } from '~/services/authentication.server';

export const loader = async ({ request }: LoaderFunctionArgs) => {
  const { org } = await processAuth(request);
  if (!org) {
    return redirect('/login');
  }
  return redirect(`/admin/${org.id}/home`);
};
