import { OrderProps } from '@oolio-group/design-ui-react';

export interface Feedback {
  feedback_id: string;
  customer_id: string;
  customer_name: string;
  order_id: string;
  order_time: string;
  order_type: string;
  organization: string;
  feedback_start: string;
  feedback_end: string;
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
  order: OrderProps['order'];
  feedback_text?: string;
}

export interface CustomerFeedbackInfo {
  question: string;
  options: string[];
  step: FeedbackStep;
  selections: string[];
  response_at: string;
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
  googleReviewEnabled: boolean;
  googleReviewLink: string;
}

export interface FeedbackSetting {
  orgId: string;
  logoUrl: string;
  logoName: string;
  color: string;
  locations: FeedbackLocationSetting[];
  notificationEnabled: boolean;
  smsEnabled: boolean;
  emailEnabled: boolean;
}

export interface UpdateFeedbackSettingInput {
  imageData: string;
  logoName: string;
  logoUrl: string;
  color: string;
  locations: FeedbackLocationSetting[];
  notificationEnabled: boolean;
  smsEnabled: boolean;
  emailEnabled: boolean;
  actionType?: UpdateFeedbackSettingType;
}

export enum UpdateFeedbackSettingType {
  NOTIFICATION_STATE = 'notification_state_change',
}

export enum FeedbackStatus {
  STARTED = 'started',
  COMPLETED = 'completed',
  IN_PROGRESS = 'in_progress',
}
