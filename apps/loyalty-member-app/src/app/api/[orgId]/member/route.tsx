import { NextRequest, NextResponse } from 'next/server';
import dayjs from 'dayjs';
import { ApiError } from '@oolio-group/loyalty-sdk';

import { createMember } from '@/actions/member';
import { EnrolmentSchema } from '@/app/[slug]/enrol/enrol.schema';
// ----------------------------------------------------------------------

export async function POST(
  req: NextRequest,
  { params }: { params: { orgId: string } },
) {
  const body = await req.json();
  const { orgId } = params;

  try {
    const validatedData = EnrolmentSchema.safeParse(body);

    if (!validatedData.success) {
      return new NextResponse(
        JSON.stringify({ status: 'Bad Request', message: 'Validation failed' }),
        {
          status: 400,
        },
      );
    }

    const response = await createMember(orgId as string, {
      firstName: body.firstName,
      lastName: body.lastName,
      email: body.email || undefined,
      phone: `${body.phone.country.callingCode} ${body.phone.phoneNumber}`,
      dob: body.dob ? dayjs(body.dob).startOf('day').valueOf() : undefined,
      preferredAddress: {
        line1: '',
        line2: '',
        city: '',
        state: '',
        suburb: '',
        country: '',
        isoCountryCode: '',
        extraAddressInfo: '',
        postalCode: body.postalCode ?? '',
      },
      enrolled: true,
    });

    return new NextResponse(JSON.stringify(response), { status: 201 });
  } catch (error) {
    if (error instanceof ApiError) {
      return new NextResponse(JSON.stringify(error.body), {
        status: 400,
      });
    }

    console.error('createMember error', error);
    return new NextResponse(JSON.stringify({ message: 'Error' }), {
      status: 500,
    });
  }
}
