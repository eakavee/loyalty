import type { Feedback } from '@/types';

export const getFeedbackState = async (
  orderId: string,
): Promise<Feedback | undefined> => {
  try {
    const response = await fetch(
      `${process.env.FEEDBACK_SERVICE_HOST}/order/${orderId}`,
      {
        method: 'GET',
        headers: {
          'Content-Type': 'application/json',
        },
      },
    );
    const data = await response.json();
    return data as Feedback;
  } catch (e) {
    console.error('error while getting settings via storeId', e);
    return {} as Feedback;
  }
};
