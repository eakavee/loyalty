import { ActionFunction } from 'react-router';
import { processAuth } from '~/services/authentication.server';
import { updateMemberBalance } from '~/services/members.server';

export const action: ActionFunction = async ({ request, params }) => {
  try {
    const memberId = params?.memberId;
    if (!memberId) {
      return;
    }
    const { org } = await processAuth(request);
    const member = await request.json();
    let result = null;
    if (memberId) {
      result = await updateMemberBalance(org.id, memberId, member);
    }
    return result;
  } catch (error) {
    if (error instanceof Error) {
      return {
        error: error.message || 'Failed to update member balance',
        message: error.message,
      };
    }

    return { error: 'An unexpected error occurred' };
  }
};
