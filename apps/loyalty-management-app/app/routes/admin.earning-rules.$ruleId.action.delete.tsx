import { ActionFunction } from '@remix-run/node';
import { processAuth } from '~/services/authentication.server';
import { deleteEarningRule } from '~/services/earning-rules.server';

export const action: ActionFunction = async ({ request, params }) => {
  const ruleId = params?.ruleId;
  if (!ruleId) {
    return;
  }
  const { org } = await processAuth(request);
  return await deleteEarningRule(org.id, ruleId);
};
