import { workflow } from '@novu/framework';
import { controlSchema, payloadSchema } from './schemas';
import { renderEmail } from '../../emails/unlock-birthday-reward/unlock-birthday-reward';

export const unlockBirthdayWorkflow = workflow(
  'unlock-birthday-reward',
  async ({ step, payload }) => {
    await step.email(
      'send-email',
      async controls => {
        return {
          subject: `It’s nearly your birthday, ${payload.member.firstName}! 🎁`,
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
