import { workflow } from '@novu/framework';
import { renderEmail } from '../../emails/summary/summary';
import { controlSchema, payloadSchema } from './schemas';

export const rewardSummaryWorkflow = workflow(
  'reward-summary',
  async ({ step, payload }) => {
    await step.email(
      'send-email',
      async controls => {
        return {
          subject: `Your ${payload.program.name} Summary`,
          body: renderEmail(controls, payload),
        };
      },
      {
        controlSchema,
      },
    );
  },
  {
    payloadSchema,
  },
);
