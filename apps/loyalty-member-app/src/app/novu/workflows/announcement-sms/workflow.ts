import { workflow } from '@novu/framework';
import { payloadSchema } from './schemas';

export const announcementSmsWorkflow = workflow(
  'announcement-sms',
  async ({ step, payload }) => {
    await step.sms('sms', async () => {
      return {
        body: `Hi ${payload.name} 👋, You can update your details and view your rewards summary for "${payload.programName}" here: ${payload.rewardUrl}`,
      };
    });
  },
  {
    payloadSchema,
  },
);
