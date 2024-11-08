import z from 'zod';

export const payloadSchema = z.object({
  rewardUrl: z.string(),
  programName: z.string(),
  name: z.string().optional(),
});
