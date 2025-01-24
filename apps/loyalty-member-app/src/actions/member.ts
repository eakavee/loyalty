'use server';

import { revalidatePath } from 'next/cache';
import dayjs from 'dayjs';
import {
  ApiError,
  EnrollmentSource,
  LoyaltyApi,
} from '@oolio-group/loyalty-sdk';

import { CONFIG } from '@/config-global';
import { ErrorResponse } from '@/lib/errors';
import {
  EnrolmentSchema,
  EnrolmentSchemaType,
} from '@/components/hook-form/schemas/enrol.schema';
import {
  ProfileSchema,
  ProfileSchemaType,
} from '@/components/hook-form/schemas/profile.schema';

// ----------------------------------------------------------------------

export async function createMember(orgId: string, data: EnrolmentSchemaType) {
  const validatedData = EnrolmentSchema.safeParse(data);
  if (!validatedData.success) {
    return {
      error: true,
      message: 'Validation Failed',
      code: 400,
    } as ErrorResponse;
  }

  const loyaltyApi = new LoyaltyApi({
    token: '',
    baseUrl: CONFIG.site.loyaltyServiceHost,
    organization: orgId,
  });

  try {
    const member = await loyaltyApi.createMember({
      firstName: data.firstName,
      lastName: data.lastName,
      email: data.email || undefined,
      phone: `${data.phone.country.callingCode} ${data.phone.phoneNumber}`,
      dob: data.dob ? dayjs(data.dob).startOf('day').valueOf() : undefined,
      preferredAddress: {
        line1: '',
        line2: '',
        city: '',
        state: '',
        suburb: '',
        country: '',
        isoCountryCode: '',
        extraAddressInfo: '',
        postalCode: data.postalCode ?? '',
      },
      enrolled: true,
      enrolledThrough: EnrollmentSource.LOYALTY_APP,
    });
    return {
      status: 'CREATED',
      data: member,
    };
  } catch (error) {
    if (error instanceof ApiError) {
      const data = error.body.data as {
        id: string;
        email: string;
        enrolled: boolean;
      };
      if (error.body.code === 'DUPLICATED_MEMBER' && data.email) {
        if (data.enrolled) {
          // Check member has email address and enrolled
          return {
            status: 'PRE_ENROLLED',
            data: error.body.data,
          };
        } else {
          // Check member has email address and not yet enroled
          const member = await loyaltyApi.enrollMember(
            data.id,
            true,
            EnrollmentSource.LOYALTY_APP,
          );
          return {
            status: 'ENROLLED',
            data: member,
          };
        }
      }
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

export async function updateMember(
  orgId: string,
  memberId: string,
  data: ProfileSchemaType,
  slug: string,
) {
  const validatedData = ProfileSchema.safeParse(data);
  if (!validatedData.success) {
    return {
      error: true,
      message: 'Validation Failed',
      code: 400,
    } as ErrorResponse;
  }

  const loyaltyApi = new LoyaltyApi({
    token: '',
    baseUrl: CONFIG.site.loyaltyServiceHost,
    organization: orgId,
  });

  try {
    const member = await loyaltyApi.getMember(memberId);

    revalidatePath(`/${slug}/member/${memberId}`);
    revalidatePath(`/${slug}/member/${memberId}/profile`);
    return await loyaltyApi.updateMember(memberId, {
      firstName: data.firstName,
      lastName: data.lastName,
      email: data.email || undefined,
      phone: `${data.phone.country.callingCode} ${data.phone.phoneNumber}`,
      // Not allow modifying member once set
      dob:
        !member.dob && data.dob
          ? dayjs(data.dob).startOf('day').valueOf()
          : undefined,
      preferredAddress: {
        line1: '',
        line2: '',
        city: '',
        state: '',
        suburb: '',
        country: '',
        isoCountryCode: '',
        extraAddressInfo: '',
        postalCode: data.postalCode ?? '',
      },
      preferences: {
        marketingEmails: data.marketing === 'on',
      },
    });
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

export async function deleteMembership(
  orgId: string,
  memberId: string,
  slug: string,
) {
  const loyaltyApi = new LoyaltyApi({
    token: '',
    baseUrl: CONFIG.site.loyaltyServiceHost,
    organization: orgId,
  });

  try {
    revalidatePath(`/${slug}/member/${memberId}`);
    return await loyaltyApi.enrollMember(memberId, false);
  } catch (error) {
    console.error(error);
    throw error;
  }
}
