import { ActionFunction } from 'react-router';
import { processAuth } from '~/services/authentication.server';
import { deleteMember } from '~/services/members.server';

export const action: ActionFunction = async ({ request, params }) => {
  try {
    const memberId = params?.memberId;
    if (!memberId) {
      return;
    }
    const { org } = await processAuth(request);
    return await deleteMember(org.id, memberId);
  } catch (error) {
    if (error instanceof Error) {
      return {
        error: error.message || 'Failed to delete member',
        message: error.message,
      };
    }

    return { error: 'An unexpected error occurred' };
  }
};
