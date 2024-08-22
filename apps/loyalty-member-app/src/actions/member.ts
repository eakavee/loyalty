'use server';

import { EnrollmentSource, LoyaltyApi, Member } from '@oolio-group/loyalty-sdk';
import { CONFIG } from '@/config-global';
// ----------------------------------------------------------------------

export async function createMember(orgId: string, data: Partial<Member>) {
  const loyaltyApi = new LoyaltyApi({
    token: '',
    baseUrl: CONFIG.site.loyaltyServiceHost,
    organization: orgId,
  });

  return await loyaltyApi.createMember({
    ...data,
    enrolledThrough: EnrollmentSource.LOYALTY_APP,
  });
}

export async function getMember(orgId: string, memberId: string) {
  const loyaltyApi = new LoyaltyApi({
    token: '',
    baseUrl: CONFIG.site.loyaltyServiceHost,
    organization: orgId,
  });

  try {
    return await loyaltyApi.getMember(memberId);
  } catch (error) {
    console.error(error);
    return;
  }
}
