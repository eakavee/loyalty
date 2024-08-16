'use server';

import { LoyaltyApi } from '@oolio-group/loyalty-sdk';
import { CONFIG } from '@/config-global';
// ----------------------------------------------------------------------

export async function getLoyaltyProgram(slug: string) {
  const loyaltyApi = new LoyaltyApi({
    token: '',
    baseUrl: CONFIG.site.loyaltyServiceHost,
    organization: slug,
  });

  try {
    return await loyaltyApi.getLoyaltyProgram();
  } catch (error) {
    console.error(error);
    return;
  }
}
