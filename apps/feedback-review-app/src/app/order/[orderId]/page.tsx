import React from 'react';
import OrderFeedback from '.';
import { getFeedbackState } from '@/helper/fetcher';
import { Feedback } from '@/types';

const Page = async ({ params }: { params: { orderId: string } }) => {
  const orderId = params?.orderId as string;
  const feedbackState = (await getFeedbackState(orderId)) as Feedback;
  return <OrderFeedback orderId={orderId} feedbackState={feedbackState} />;
};

export default Page;
export const dynamic = 'force-dynamic';
