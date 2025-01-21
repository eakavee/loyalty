import {
  birthdayWorkflow,
  rewardSummaryWorkflow,
  unlockBirthdayWorkflow,
  unlockRewardWorkflow,
  welcomeMemberWorkflow,
} from '@/app/novu/workflows';
import { announcementSmsWorkflow } from '@/app/novu/workflows/announcement-sms';
import { rewardSummarySmsWorkflow } from '@/app/novu/workflows/summary-sms';
import { serve } from '@novu/framework/next';

export const { GET, POST, OPTIONS } = serve({
  workflows: [
    welcomeMemberWorkflow,
    unlockRewardWorkflow,
    rewardSummaryWorkflow,
    rewardSummarySmsWorkflow,
    announcementSmsWorkflow,
    birthdayWorkflow,
    unlockBirthdayWorkflow,
  ],
});
