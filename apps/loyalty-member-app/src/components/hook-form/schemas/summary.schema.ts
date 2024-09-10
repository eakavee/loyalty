import { z as zod } from 'zod';

export type ViewSummarySchemaType = zod.infer<typeof ViewSummarySchema>;

export const ViewSummarySchema = zod.object({
  email: zod.string().min(1, { message: 'Required' }).email({
    message: 'Invalid',
  }),
});
