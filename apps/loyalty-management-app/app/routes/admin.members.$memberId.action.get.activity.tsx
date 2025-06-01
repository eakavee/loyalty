import { LoaderFunction } from 'react-router';
import { processAuth } from '~/services/authentication.server';
import { getMemberActivity } from '~/services/members.server';

export const loader: LoaderFunction = async ({ request, params }) => {
  try {
    const memberId = params?.memberId;
    if (!memberId) {
      return;
    }
    const url = new URL(request.url);
    const cursor = url.searchParams.get('cursor') || '';
    const { org } = await processAuth(request);
    const result = await getMemberActivity(org.id, memberId, cursor, 5);
    return result;
  } catch (error) {
    if (error instanceof Error) {
      return {
        error: error.message || 'Failed to get member activity',
        message: error.message,
      };
    }

    return { error: 'An unexpected error occurred' };
  }
};
