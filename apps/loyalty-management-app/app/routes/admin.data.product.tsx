import { ActionFunction } from '@remix-run/node';
import { getProductsFromLocation } from '~/services/oom/products.server';

export const loader: ActionFunction = async ({ request }) => {
  const url = new URL(request.url);
  const locations = url.searchParams.getAll('location');
  const orgId = url.searchParams.get('orgId');
  let result = null;
  if (!locations || !orgId) {
    throw new Error('Missing parameters');
  }

  result = await getProductsFromLocation(locations, orgId);
  return result;
};
