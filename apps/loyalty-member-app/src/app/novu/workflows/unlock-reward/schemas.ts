import z from 'zod';
import { commonControlSchema } from '../common';

export const payloadSchema = z.object({
  program: z.object({
    name: z.string(),
    logo: z.string().optional(),
    rewards: z.array(z.string()),
  }),
  memberId: z.string(),
  rewardUrl: z.string().optional(),
});
export const controlSchema = commonControlSchema.extend({
  subject: z.string().default('You have earned a new reward!'),
  thankYouMsg: z
    .string()
    .default(
      'Thank you for your continued support and engagement. Your loyalty means the world to us, and we’re excited to offer you this well-deserved reward.',
    ),
  redeemInstructionsMsg: z
    .string()
    .default(
      'To redeem your reward, simply show your member card or tell us your phone number on your next purchase.',
    ),
});
