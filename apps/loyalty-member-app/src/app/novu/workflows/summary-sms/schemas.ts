import z from 'zod';

export const payloadSchema = z.object({
  memberUrl: z.string(),
  programName: z.string(),
  name: z.string().optional(),
});
