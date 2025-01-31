import { LoaderFunctionArgs, json } from '@remix-run/node';
import { getFeedbackSummaries } from '~/services/feedback.server';
import { endOfDay, startOfDay } from 'date-fns';
import { jsonWithError } from 'remix-toast';
import { FeedbackSummaries } from '~/types/feedback';

export async function loader({ request }: LoaderFunctionArgs) {
  console.log('loader');
  const url = new URL(request.url);
  const location = url.searchParams.get('location') || '';
  const start = url.searchParams.get('start') || '';
  const end = url.searchParams.get('end') || '';
  const orgId = url.searchParams.get('orgId') || '';
  const orderType = url.searchParams.get('orderType') || '';

  const filters = {
    location: location,
    startTime: `${startOfDay(new Date(Number(start))).getTime()}`,
    endTime: `${endOfDay(new Date(Number(end))).getTime()}`,
    organization: orgId,
    orderType: orderType,
  };
  try {
    const feedbacksRes = await getFeedbackSummaries(filters);
    if (feedbacksRes.errMes) {
      return jsonWithError({} as FeedbackSummaries, feedbacksRes.errMes);
    }
    return json(feedbacksRes.data);
  } catch (error) {
    return jsonWithError(
      {} as FeedbackSummaries,
      'An error occurred while fetching feedbacks data',
    );
  }
}
