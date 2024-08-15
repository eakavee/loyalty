import z from 'zod';

export const commonControlSchema = z.object({
  subject: z.string(),
});

export type CommonControlSchema = z.infer<typeof commonControlSchema>;
