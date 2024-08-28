'use server';

import { LoyaltyApi } from '@oolio-group/loyalty-sdk';
import { CONFIG } from '@/config-global';

export async function getEarningRule(orgId: string) {
  const loyaltyApi = new LoyaltyApi({
    token: '',
    baseUrl: CONFIG.site.loyaltyServiceHost,
    organization: orgId,
  });

  try {
    return await loyaltyApi.getEarningRules();
  } catch (error) {
    console.error(error);
    return;
  }
}
