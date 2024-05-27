import { ActionFunction } from '@remix-run/node';
import { processAuth } from '~/services/authentication.server';
import { deleteRewardRule } from '~/services/reward-rules.server';

export const action: ActionFunction = async ({ request, params }) => {
  const ruleId = params?.ruleId;
  if (!ruleId) {
    return;
  }
  const { org } = await processAuth(request);
  return await deleteRewardRule(org.id, ruleId);
};
