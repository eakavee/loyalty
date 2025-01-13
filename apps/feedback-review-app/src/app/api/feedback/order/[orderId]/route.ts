import { NextResponse } from 'next/server';

export async function GET(
  request: Request,
  { params }: { params: { orderId: string } },
) {
  try {
    const { orderId } = params;
    const response = await fetch(
      `${process.env.FEEDBACK_SERVICE_HOST}/api/feedback/order/${orderId}`,
      {
        headers: {
          'Content-Type': 'application/json',
        },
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
