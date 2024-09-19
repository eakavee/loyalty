import { workflow } from '@novu/framework';
import { payloadSchema } from './schemas';

export const rewardSummarySmsWorkflow = workflow(
  'reward-summary-sms',
  async ({ step, payload }) => {
    await step.sms('sms', async () => {
      return {
        body: `Hi ${
          payload.name ? payload.name : ''
        }👋 You can view your rewards summary for ${
          payload.programName
        } here: ${payload.memberUrl}!`,
      };
    });
  },
  {
    payloadSchema,
  },
);
