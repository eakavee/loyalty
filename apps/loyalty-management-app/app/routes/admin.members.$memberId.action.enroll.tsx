import { ActionFunction } from 'react-router';
import { processAuth } from '~/services/authentication.server';
import { enrollMember } from '~/services/members.server';

export const action: ActionFunction = async ({ request, params }) => {
  try {
    const memberId = params?.memberId;
    if (!memberId) {
      return;
    }
    const { org } = await processAuth(request);
    const enrollInput = await request.json();
    let result = null;
    if (memberId) {
      result = await enrollMember(org.id, memberId, enrollInput);
    }
    return result;
  } catch (error) {
    if (error instanceof Error) {
      return {
        error: error.message || 'Failed to enroll member',
        message: error.message,
      };
    }

    return { error: 'An unexpected error occurred' };
  }
};
