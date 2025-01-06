import { workflow } from '@novu/framework';
import { controlSchema, payloadSchema } from './schemas';
import { renderEmail } from '../../emails/birthday/birthday';

export const birthdayWorkflow = workflow(
  'birthday',
  async ({ step, payload }) => {
    await step.email(
      'send-email',
      async controls => {
        return {
          subject: `Happy birthday ${payload.member.firstName}!🥳`,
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
