import { LoaderFunctionArgs, json } from '@remix-run/node';
import { getFeedbacks } from '~/services/feedback.server';
import { endOfDay, startOfDay } from 'date-fns';
import { jsonWithError } from 'remix-toast';

export async function loader({ request }: LoaderFunctionArgs) {
  const url = new URL(request.url);
  const location = url.searchParams.get('location') || '';
  const start = url.searchParams.get('start') || '';
  const end = url.searchParams.get('end') || '';
  const orgId = url.searchParams.get('orgId') || '';
  const filters = {
    location: location,
    startTime: `${startOfDay(new Date(Number(start))).getTime()}`,
    endTime: `${endOfDay(new Date(Number(end))).getTime()}`,
    organization: orgId,
  };
  try {
    const feedbacksRes = await getFeedbacks(filters);
    if (feedbacksRes.errMes) {
      return jsonWithError({ feedbacks: [] }, feedbacksRes.errMes);
    }
    return json({ feedbacks: feedbacksRes.data });
  } catch (error) {
    return jsonWithError(
      { feedbacks: [] },
      'An error occurred while fetching feedbacks data',
    );
  }
}
