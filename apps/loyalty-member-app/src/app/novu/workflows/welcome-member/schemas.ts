import z from 'zod';
import { commonControlSchema } from '../common';

export const payloadSchema = z.object({
  program: z.object({
    name: z.string(),
    term: z.string(),
    earningRule: z.string().optional(),
    logo: z.string().optional(),
  }),
  memberId: z.string(),
  rewardUrl: z.string().optional(),
});
export const controlSchema = commonControlSchema.extend({
  subject: z.string().default('Welcome!'),
});
