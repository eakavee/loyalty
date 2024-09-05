import { workflow } from '@novu/framework';
import { controlSchema, payloadSchema } from './schemas';
import { renderEmail } from '../../emails/unlock-reward/unlock-reward';

export const unlockRewardWorkflow = workflow(
  'unlock-reward',
  async ({ step, payload }) => {
    await step.email(
      'send-email',
      async controls => {
        return {
          subject: `You've earned ${
            payload.program.rewards.length > 1 ? 'new rewards' : 'a new reward'
          }!`,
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
