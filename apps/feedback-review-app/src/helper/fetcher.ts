import type { Feedback, LocationSetting } from '@/types';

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
          'Cache-Control': 'no-cache',
        },
      },
    );
    const data = await response.json();
    return data as Feedback;
  } catch (e) {
    console.error('error while getting order state', e);
    return {} as Feedback;
  }
};

export const getFeedbackLocationSetting = async (
  locationId: string,
): Promise<LocationSetting | undefined> => {
  try {
    const response = await fetch(
      `${process.env.FEEDBACK_SERVICE_HOST}/location/${locationId}/setting`,
      {
        method: 'GET',
        headers: {
          'Content-Type': 'application/json',
        },
      },
    );
    const data = await response.json();
    return data as LocationSetting;
  } catch (e) {
    console.error('error while getting setting', e);
    return {} as LocationSetting;
  }
};
