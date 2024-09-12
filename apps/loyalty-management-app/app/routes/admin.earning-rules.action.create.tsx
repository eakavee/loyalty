import { ActionFunction } from '@remix-run/node';
import { processAuth } from '~/services/authentication.server';
import { createEarningRule } from '~/services/earning-rules.server';

export const action: ActionFunction = async ({ request }) => {
  const { org } = await processAuth(request);
  const rule = await request.json();
  let result = null;
  result = await createEarningRule(org.id, rule);
  return result;
};
