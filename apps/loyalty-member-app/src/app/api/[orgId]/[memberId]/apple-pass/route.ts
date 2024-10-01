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
      `${CONFIG.site.loyaltyServiceHost}/apple-wallet/organization/${orgId}/members/${memberId}/v1/pass`,
    );

    if (!response.ok) {
      return NextResponse.json(
        { message: `Failed to generate Apple Pass` },
        { status: 500 },
      );
    }

    const blobData = await response.blob();

    // Convert blob to buffer
    const arrayBuffer = await blobData.arrayBuffer();
    const buffer = Buffer.from(arrayBuffer);

    return new NextResponse(buffer, {
      headers: {
        'Content-Type':
          response.headers.get('Content-Type') ||
          'application/vnd.apple.pkpass',
      },
    });
  } catch (error) {
    console.error(error);
    return NextResponse.json(
      { message: `Internal server error` },
      { status: 500 },
    );
  }
}
