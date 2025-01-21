'use server';

import { ApiError, EventType, LoyaltyApi } from '@oolio-group/loyalty-sdk';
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

export async function getBirthdayRewardEnablement(orgId: string) {
  const loyaltyApi = new LoyaltyApi({
    token: '',
    baseUrl: CONFIG.site.loyaltyServiceHost,
    organization: orgId,
  });

  try {
    const rewardRules = await loyaltyApi.getEventBaseRewardRules();
    if (rewardRules) {
      return (
        rewardRules.find(r => r.eventType === EventType.BIRTHDAY)?.isActive ??
        false
      );
    }
    return false;
  } catch (error) {
    console.error(error);
    throw error;
  }
}
