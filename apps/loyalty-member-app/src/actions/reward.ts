'use server';

import { LoyaltyApi } from '@oolio-group/loyalty-sdk';

import { CONFIG } from '@/config-global';

// ----------------------------------------------------------------------

export async function getMemberRewards(orgId: string, memberId: string) {
  const loyaltyApi = new LoyaltyApi({
    token: '',
    baseUrl: CONFIG.site.loyaltyServiceHost,
    organization: orgId,
  });

  try {
    return await loyaltyApi.getMemberAvailableRewards(memberId);
  } catch (error) {
    console.error(error);
    throw error;
  }
}

export async function sendRewardSummary(orgId: string, memberId: string) {
  const loyaltyApi = new LoyaltyApi({
    token: '',
    baseUrl: CONFIG.site.loyaltyServiceHost,
    organization: orgId,
  });

  try {
    return await loyaltyApi.sendRewardSummary(memberId);
  } catch (error) {
    console.error(error);
    throw error;
  }
}
