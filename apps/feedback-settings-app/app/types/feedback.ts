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
  score: string;
}

export interface FeedbackSetting {
  org_Id: string;
  logo_url: string;
  color: string;
}

export enum FeedbackStatus {
  STARTED = 'started',
  COMPLETED = 'completed',
  IN_PROGRESS = 'in_progress',
}
