import { ActionFunction } from '@remix-run/node';
import { processAuth } from '~/services/authentication.server';
import { updateRewardRule } from '~/services/reward-rules.server';

export const action: ActionFunction = async ({ request, params }) => {
  const ruleId = params?.ruleId;
  if (!ruleId) {
    return;
  }
  const { org } = await processAuth(request);
  const body = await request.formData();
  let result = null;
  const rule = JSON.parse(body.get('json') as string);
  if (rule.id) {
    result = await updateRewardRule(org.id, rule.id, rule);
  }
  return result;
};
