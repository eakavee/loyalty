import z from 'zod';
import { commonControlSchema } from '../common';

export const payloadSchema = z.object({
  program: z.object({
    name: z.string(),
    term: z.string(),
    logo: z.string().optional(),
    rewards: z.array(
      z.object({
        name: z.string(),
        points: z.number().optional(),
        location: z.array(z.string()),
      }),
    ),
  }),
  member: z.object({
    memberId: z.string(),
    balance: z.number(),
  }),
  rewardUrl: z.string().optional(),
});

export const controlSchema = commonControlSchema.extend({
  subject: z.string().default('Your Reward Summary'),
  pointsUpdateMessage: z
    .string()
    .default(
      `We hope you're enjoying your membership! Here’s a quick update on your points and rewards:`,
    ),
  appLinkText: z.string().default('View points and rewards on our app!'),
  redeemRewardsMessage: z.string()
    .default(`Don't miss out on using your rewards. Access our member app
  to easily view your points balance and redeem your rewards anytime!`),
});
