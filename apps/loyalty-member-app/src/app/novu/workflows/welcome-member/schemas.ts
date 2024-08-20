import z from 'zod';
import { commonControlSchema } from '../common';

export const payloadSchema = z.object({
  program: z.object({
    name: z.string(),
    term: z.string(),
    earningRules: z.array(z.string()),
    logo: z.string().optional(),
  }),
  memberId: z.string(),
  rewardUrl: z.string().optional(),
});
export const controlSchema = commonControlSchema.extend({
  subject: z.string().default('Welcome!'),
  greetingMsg: z
    .string()
    .default(
      'We are thrilled to have you on board. As a valued member, you will enjoy exclusive benefits, special discounts, and other unique offers.',
    ),
  briefIntroMsg: z
    .string()
    .default(
      'Your loyalty points are ready to be earned with every purchase. Start shopping and watch your rewards grow!',
    ),
});
