export interface Feedback {
  feedback_id: string;
  customer_id: string;
  customer_name: string;
  order_id: string;
  order_time: string;
  order_type: string;
  organization: string;
  feedback_start: string;
  status: FeedbackStatus;
  oom_location_name: string;
  oom_location_id: string;
  pos_location_id: string;
  summary: string;
  score: string;
  last_pending_step: FeedbackStep;
  data: CustomerFeedbackInfo[];
  review_choices: {
    MSG: string;
    TONE: string;
  }[];
  feedback_text: string;
}

export interface CustomerFeedbackInfo {
  question: string;
  options: string[];
  step: FeedbackStep;
  selections: string[];
  isStepIgnored?: boolean;
}

export enum FeedbackStatus {
  NOT_STARTED = 'not_started',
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
  ignorePositiveSelection?: boolean;
}

export interface ReviewPayload {
  choices: string[];
}

export interface FinishPayload {
  feedback_text: string;
}

export enum FeedbackStep {
  NOT_STARTED = 'not_started',
  START = 'start',
  POSITIVE_CHAT = 'positive_chat',
  NEGATIVE_CHAT = 'negative_chat',
  REVIEW = 'review',
  FINISH = 'finish',
  COMPLETED = 'completed',
}

export interface FeedbackOptionState {
  value: string;
  isSelected: boolean;
}
