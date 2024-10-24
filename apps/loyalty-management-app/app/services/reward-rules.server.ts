import { LOYALTY_SERVICE_HOST } from '~/config/config.server';
import { RewardRule, RewardRules } from '~/models/reward-rules';

export const getRewardRule = async (orgId: string) => {
  const response = await fetch(
    `${LOYALTY_SERVICE_HOST}/organization/${orgId}/reward-rule`,
  );

  if (response.status === 404) {
    return null;
  }

  return response.json() as Promise<RewardRules>;
};

export const getEventRewardRule = async (orgId: string) => {
  const response = await fetch(
    `${LOYALTY_SERVICE_HOST}/organization/${orgId}/reward-rule/event-based`,
  );

  if (response.status === 404) {
    return null;
  }

  const rewardRules = (await response.json()) as Array<RewardRule>;

  const rewardRulesMap = rewardRules.reduce((acc, rule) => {
    acc[rule.eventType] = rule;
    return acc;
  }, {} as Record<string, RewardRule>);

  return rewardRulesMap;
};

export const createRewardRule = async (
  orgId: string,
  rewardRule: RewardRule,
) => {
  const response = await fetch(
    `${LOYALTY_SERVICE_HOST}/organization/${orgId}/reward-rule`,
    { method: 'POST', body: JSON.stringify(rewardRule) },
  );

  return response.json() as Promise<RewardRule>;
};

export const updateRewardRule = async (
  orgId: string,
  rewardRuleId: string,
  rewardRule: RewardRule,
) => {
  const response = await fetch(
    `${LOYALTY_SERVICE_HOST}/organization/${orgId}/reward-rule/${rewardRuleId}`,
    { method: 'PATCH', body: JSON.stringify(rewardRule) },
  );

  return response.json() as Promise<RewardRule>;
};

export const deleteRewardRule = async (orgId: string, rewardRuleId: string) => {
  const response = await fetch(
    `${LOYALTY_SERVICE_HOST}/organization/${orgId}/reward-rule/${rewardRuleId}`,
    { method: 'DELETE' },
  );

  return response.json() as Promise<RewardRule>;
};
