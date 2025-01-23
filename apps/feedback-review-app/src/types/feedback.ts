export interface Feedback {
  feedback_id: string;
  customer_id: string;
  order_id: string;
  order_time: string;
  order_type: string;
  location_id: string;
  organization: string;
  feedback_start: string;
  start_question: string;
  status: FeedbackStatus;
  oom_location_name: string;
}

export enum FeedbackStatus {
  STARTED = 'started',
  COMPLETED = 'completed',
  IN_PROGRESS = 'in_progress',
}

export interface FeedbackApiResponse {
  // Add specific response types here
  [key: string]: unknown;
}

export interface ChatPayload {
  choices: string[];
  flow: 'positive' | 'negative';
}

export interface ReviewPayload {
  choices: string[];
}

export interface FinishPayload {
  feedback_text: string;
}

export type FeedbackQuestion = {
  question: string;
  options: string[];
  isFeedbackGiven: boolean;
  logo_url: string;
  locationEnabled: boolean;
};

export type ReviewResponse = {
  review_choices: {
    MSG: string;
    TONE: string;
  }[];
  session_id: string;
};

export type HomeProps = {
  orderId: string;
  feedbackState: Feedback;
};

export enum FeedbackStep {
  START = 1,
  POSITIVE_CHAT = 2,
  NEGATIVE_CHAT = 3,
  REVIEW = 4,
  FINISH = 5,
}
