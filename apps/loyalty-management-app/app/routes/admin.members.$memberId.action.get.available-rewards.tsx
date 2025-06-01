import { ActionFunction } from 'react-router';
import { processAuth } from '~/services/authentication.server';
import { getMemberAvailableRewards } from '~/services/members.server';

export const action: ActionFunction = async ({ request, params }) => {
  try {
    const memberId = params?.memberId;
    if (!memberId) {
      return;
    }
    const { org } = await processAuth(request);
    const result = await getMemberAvailableRewards(org.id, memberId);
    return result;
  } catch (error) {
    if (error instanceof Error) {
      return {
        error: error.message || 'Failed to get available rewards',
        message: error.message,
      };
    }

    return { error: 'An unexpected error occurred' };
  }
};
