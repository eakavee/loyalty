import { NextResponse } from 'next/server';
import type { ReviewPayload } from '@/types';

export async function POST(
  request: Request,
  { params }: { params: { orderId: string } },
) {
  try {
    const { orderId } = params;
    const body: ReviewPayload = await request.json();

    const response = await fetch(
      `${process.env.FEEDBACK_SERVICE_HOST}/order/${orderId}/review`,
      {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          Authorization:
            'Bearer ' + process.env.FEEDBACK_SERVICE_HOST_API_TOKEN,
        },
        body: JSON.stringify(body),
      },
    );

    const data = await response.json();
    return NextResponse.json(data);
  } catch (error) {
    return NextResponse.json(
      { error: 'Internal Server Error' },
      { status: 500 },
    );
  }
}
