import { NextResponse } from 'next/server';
import type { NextRequest } from 'next/server';

import { CONFIG } from '@/config-global';

// cache passes for 30 seconds
export const revalidate = 30;

interface Params {
  orgId: string;
  memberId: string;
}
export async function GET(
  _request: NextRequest,
  { params }: { params: Params },
) {
  const { orgId, memberId } = params;
  try {
    const response = await fetch(
      `${CONFIG.site.loyaltyServiceHost}/google-wallet/organization/${orgId}/members/${memberId}/pass`,
    );

    const data = await response.json();
    if (!response.ok || !data?.url) {
      return NextResponse.json(
        { message: `Failed to generate Google Pass` },
        { status: 500 },
      );
    }

    return NextResponse.redirect(data.url);
  } catch (error) {
    console.error(error);
    return NextResponse.json(
      { message: `Internal server error` },
      { status: 500 },
    );
  }
}
