import { workflow } from '@novu/framework';
import { renderEmail } from '../../emails/welcome-member/welcome-member';
import { controlSchema, payloadSchema } from './schemas';

export const welcomeMemberWorkflow = workflow(
  'welcome-member',
  async ({ step, payload }) => {
    await step.email(
      'send-email',
      async controls => {
        return {
          subject: `Welcome to ${payload.program.name}!`,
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
