import type {
  ChatPayload,
  Feedback,
  FinishPayload,
  ReviewPayload,
} from '@/types';

const apiFetch = async <T>(
  endpoint: string,
  options: RequestInit = {},
): Promise<T> => {
  const response = await fetch(endpoint, {
    ...options,
    headers: {
      'Content-Type': 'application/json',
      ...options.headers,
    },
  });
  if (!response.ok) {
    const errorText = await response.text();
    throw new Error(errorText);
  }

  const result = await response.json();
  if (result.error) {
    throw new Error(result.error);
  }
  return result;
};

export const getFeedbackAPIs = (orderId: string) => {
  const feedbackStart = async () => {
    return apiFetch<Feedback>(`/api/feedback/order/${orderId}/start`, {
      method: 'POST',
    });
  };

  const feedbackNegativeChat = async (
    choices: string[],
    ignorePositiveSelection?: boolean,
  ) => {
    const payload: ChatPayload = {
      choices,
      flow: 'negative',
      ignorePositiveSelection,
    };
    return apiFetch<Feedback>(`/api/feedback/order/${orderId}/chat`, {
      method: 'POST',
      body: JSON.stringify(payload),
    });
  };

  const feedbackPositiveChat = async (choices: string[]) => {
    const payload: ChatPayload = {
      choices,
      flow: 'positive',
    };
    return apiFetch<Feedback>(`/api/feedback/order/${orderId}/chat`, {
      method: 'POST',
      body: JSON.stringify(payload),
    });
  };

  const feedbackReview = async (choices: string[]) => {
    const payload: ReviewPayload = { choices };
    return apiFetch<Feedback>(`/api/feedback/order/${orderId}/review`, {
      method: 'POST',
      body: JSON.stringify(payload),
    });
  };

  const feedbackFinish = async (feedback_text: string) => {
    const payload: FinishPayload = { feedback_text };
    return apiFetch<Feedback>(`/api/feedback/order/${orderId}/finish`, {
      method: 'POST',
      body: JSON.stringify(payload),
    });
  };

  return {
    feedbackStart,
    feedbackNegativeChat,
    feedbackPositiveChat,
    feedbackReview,
    feedbackFinish,
  };
};
