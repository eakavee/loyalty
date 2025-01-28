import React from 'react';
import OrderFeedback from '.';
import { getFeedbackLocationSetting, getFeedbackState } from '@/helper/fetcher';
import { Feedback } from '@/types';
export const revalidate = 0;

const Page = async ({ params }: { params: { orderId: string } }) => {
  const orderId = params?.orderId as string;
  const feedbackState = (await getFeedbackState(orderId)) as Feedback;
  const oomLocationId = feedbackState?.oom_location_id;
  const locationSetting = await getFeedbackLocationSetting(oomLocationId);
  return (
    <OrderFeedback
      orderId={orderId}
      currentFeedbackState={feedbackState}
      locationSetting={locationSetting}
    />
  );
};

export default Page;
export const dynamic = 'force-dynamic';
