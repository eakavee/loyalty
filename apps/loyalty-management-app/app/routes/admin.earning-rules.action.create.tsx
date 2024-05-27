import { ActionFunction } from '@remix-run/node';
import { processAuth } from '~/services/authentication.server';
import { createEarningRule } from '~/services/earning-rules.server';

export const action: ActionFunction = async ({ request }) => {
  const { org } = await processAuth(request);
  const body = await request.formData();
  let result = null;
  const rule = JSON.parse(body.get('json') as string);
  result = await createEarningRule(org.id, rule);
  return result;
};
