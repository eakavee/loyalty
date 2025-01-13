import type {
  ChatPayload,
  FeedbackQuestion,
  FinishPayload,
  ReviewPayload,
  ReviewResponse,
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

  return response.json();
};

export const getFeedbackAPIs = (orderId: string) => {
  const feedbackStart = async () => {
    return apiFetch<FeedbackQuestion>(`/api/feedback/order/${orderId}/start`, {
      method: 'POST',
    });
  };

  const feedbackNegativeChat = async (choices: string[]) => {
    const payload: ChatPayload = {
      choices,
      flow: 'negative',
    };
    return apiFetch<FeedbackQuestion>(`/api/feedback/order/${orderId}/chat`, {
      method: 'POST',
      body: JSON.stringify(payload),
    });
  };

  const feedbackPositiveChat = async (choices: string[]) => {
    const payload: ChatPayload = {
      choices,
      flow: 'positive',
    };
    return apiFetch<FeedbackQuestion>(`/api/feedback/order/${orderId}/chat`, {
      method: 'POST',
      body: JSON.stringify(payload),
    });
  };

  const feedbackReview = async (choices: string[]) => {
    const payload: ReviewPayload = { choices };
    return apiFetch<ReviewResponse>(`/api/feedback/order/${orderId}/review`, {
      method: 'POST',
      body: JSON.stringify(payload),
    });
  };

  const feedbackFinish = async (feedback_text: string) => {
    const payload: FinishPayload = { feedback_text };
    return apiFetch(`/api/feedback/order/${orderId}/finish`, {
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
