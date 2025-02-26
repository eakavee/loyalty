import z from 'zod';
import { commonControlSchema } from '../common';

export const payloadSchema = z.object({
  member: z.object({
    firstName: z.string(),
    lastName: z.string().optional(),
    id: z.string(),
  }),
  program: z.object({
    name: z.string(),
    logo: z.string().optional(),
  }),
  rewardUrl: z.string().optional(),
  birthdayMsg: z
    .string()
    .default(
      'Here’s a special birthday reward for you! You can redeem it anytime during your birthday month. Thank you for being a valued member!',
    ),
});
export const controlSchema = commonControlSchema.extend({
  subject: z.string().default('It’s nearly your birthday! 🎁'),
  redeemInstructionsMsg: z
    .string()
    .default(
      'To redeem your reward, simply show your member card or tell us your phone number on your next purchase.',
    ),
});
