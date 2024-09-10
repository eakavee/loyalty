'use server';

import { ApiError, LoyaltyApi } from '@oolio-group/loyalty-sdk';
import { ErrorResponse } from '@/lib/errors';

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

export async function sendRewardSummary(
  orgId: string,
  email: string,
): Promise<unknown | ErrorResponse> {
  const loyaltyApi = new LoyaltyApi({
    token: '',
    baseUrl: CONFIG.site.loyaltyServiceHost,
    organization: orgId,
  });

  try {
    const result = await loyaltyApi.sendRewardSummary(email);
    return result;
  } catch (error) {
    if (error instanceof ApiError) {
      return {
        error: true,
        code: error.body.code,
        message: error.body.message,
      } as ErrorResponse;
    }

    console.error(error);
    return {
      error: true,
      message: 'Error',
      code: 500,
    } as ErrorResponse;
  }
}
