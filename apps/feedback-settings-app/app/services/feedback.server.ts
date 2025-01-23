import type { DataResponse } from '@oolio-group/oom-types';
import {
  FEEDBACK_SERVICE_HOST,
  FEEDBACK_SERVICE_HOST_TOKEN,
} from '~/config.server';

import type {
  Feedback,
  FeedbackSetting,
  FeedbackSummaries,
  UpdateFeedbackSettingInput,
} from '~/types/feedback';

export const getFeedbacks = async (input: {
  startTime: string;
  endTime: string;
  location: string;
  organization: string;
  cursor?: string;
}): Promise<DataResponse<Feedback[]>> => {
  try {
    const response = await fetch(`${FEEDBACK_SERVICE_HOST}/feedbacks`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        Authorization: 'Bearer ' + FEEDBACK_SERVICE_HOST_TOKEN,
      },
      body: JSON.stringify(input),
    });
    const result = await response.json();
    if (result.error) {
      return {
        errMes: result.error,
        data: [],
      };
    }
    return {
      data: result as Feedback[],
    };
  } catch (error) {
    console.log('error', error);
    return {
      errMes: 'Failed to get feedbacks',
      data: [],
    };
  }
};

export const getFeedbackSetting = async (
  orgId: string,
): Promise<DataResponse<FeedbackSetting>> => {
  try {
    const response = await fetch(
      `${FEEDBACK_SERVICE_HOST}/organization/${orgId}/setting`,
      {
        method: 'GET',
        headers: {
          'Content-Type': 'application/json',
          Authorization: 'Bearer ' + FEEDBACK_SERVICE_HOST_TOKEN,
        },
      },
    );
    const result = await response.json();
    if (result?.error) {
      return {
        errMes: result?.error,
        data: {} as FeedbackSetting,
      };
    }
    return {
      data: result as FeedbackSetting,
    };
  } catch (error) {
    console.log('error', error);
    return {
      errMes: 'Failed to get feedback setting',
      data: {} as FeedbackSetting,
    };
  }
};

export const updateFeedbackSetting = async (
  orgId: string,
  input: UpdateFeedbackSettingInput,
): Promise<string> => {
  try {
    const response = await fetch(
      `${FEEDBACK_SERVICE_HOST}/organization/${orgId}/setting`,
      {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          Authorization: 'Bearer ' + FEEDBACK_SERVICE_HOST_TOKEN,
        },
        body: JSON.stringify(input),
      },
    );
    const result = await response.json();
    if (result.error) {
      return result.error;
    }
    return '';
  } catch (error) {
    console.log('error', error);
    return 'Failed to update feedback setting';
  }
};

export const getFeedbackSummaries = async (input: {
  startTime: string;
  endTime: string;
  location: string;
  organization: string;
  cursor?: string;
}): Promise<DataResponse<FeedbackSummaries>> => {
  try {
    const response = await fetch(`${FEEDBACK_SERVICE_HOST}/summaries`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        Authorization: 'Bearer ' + FEEDBACK_SERVICE_HOST_TOKEN,
      },
      body: JSON.stringify(input),
    });
    const result = await response.json();
    if (result.error) {
      return {
        errMes: result.error,
        data: {} as FeedbackSummaries,
      };
    }
    return {
      data: result as FeedbackSummaries,
    };
  } catch (error) {
    console.log('error', error);
    return {
      errMes: 'Failed to get feedbacks',
      data: {} as FeedbackSummaries,
    };
  }
};
