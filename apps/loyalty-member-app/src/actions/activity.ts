'use server';

import { LoyaltyApi } from '@oolio-group/loyalty-sdk';

import { CONFIG } from '@/config-global';

// ----------------------------------------------------------------------

export async function getMemberActivity(orgId: string, memberId: string) {
  const loyaltyApi = new LoyaltyApi({
    token: '',
    baseUrl: CONFIG.site.loyaltyServiceHost,
    organization: orgId,
  });

  try {
    const activities = await loyaltyApi.getMemberActivity(memberId);
    return { ...activities, items: activities.items.reverse() };
  } catch (error) {
    console.error(error);
    throw error;
  }
}
