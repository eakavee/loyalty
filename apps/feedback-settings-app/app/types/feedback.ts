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
  summary: string;
  customer_name: string;
  oom_location_name: string;
  score: string;
}

export interface FeedbackSummaries {
  avg_score: number;
  completed: number;
  started: number;
  negative_words: { text: string; value: number }[];
  positive_words: { text: string; value: number }[];
}

export interface FeedbackLocationSetting {
  id: string;
  name: string;
  enabled: boolean;
}

export interface FeedbackSetting {
  orgId: string;
  logoUrl: string;
  logoName: string;
  color: string;
  locations: FeedbackLocationSetting[];
}

export interface UpdateFeedbackSettingInput {
  imageData: string;
  logoName: string;
  logoUrl: string;
  color: string;
  locations: FeedbackLocationSetting[];
}

export enum FeedbackStatus {
  STARTED = 'started',
  COMPLETED = 'completed',
  IN_PROGRESS = 'in_progress',
}
