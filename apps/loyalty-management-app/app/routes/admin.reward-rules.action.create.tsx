import { ActionFunction } from '@remix-run/node';
import { processAuth } from '~/services/authentication.server';
import { createRewardRule } from '~/services/reward-rules.server';

export const action: ActionFunction = async ({ request }) => {
  const { org } = await processAuth(request);
  const rule = await request.json();
  let result = null;
  result = await createRewardRule(org.id, rule);
  return result;
};
