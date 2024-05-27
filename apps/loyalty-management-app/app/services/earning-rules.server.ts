import { LOYALTY_SERVICE_HOST } from '~/config/config.server';
import { EarningRules, EarningRule } from '~/models/earning-rules';

export const getEarningRule = async (orgId: string) => {
  const response = await fetch(
    `${LOYALTY_SERVICE_HOST}/organization/${orgId}/earning-rule`,
  );

  if (response.status === 404) {
    return null;
  }

  return response.json() as Promise<EarningRules>;
};

export const createEarningRule = async (
  orgId: string,
  earningRule: EarningRule,
) => {
  const response = await fetch(
    `${LOYALTY_SERVICE_HOST}/organization/${orgId}/earning-rule`,
    { method: 'POST', body: JSON.stringify(earningRule) },
  );

  return response.json() as Promise<EarningRule>;
};

export const updateEarningRule = async (
  orgId: string,
  earningRuleId: string,
  earningRule: EarningRule,
) => {
  const response = await fetch(
    `${LOYALTY_SERVICE_HOST}/organization/${orgId}/earning-rule/${earningRuleId}`,
    { method: 'PATCH', body: JSON.stringify(earningRule) },
  );

  return response.json() as Promise<EarningRule>;
};

export const deleteEarningRule = async (
  orgId: string,
  earningRuleId: string,
) => {
  const response = await fetch(
    `${LOYALTY_SERVICE_HOST}/organization/${orgId}/earning-rule/${earningRuleId}`,
    { method: 'DELETE' },
  );

  return response.json() as Promise<EarningRule>;
};
