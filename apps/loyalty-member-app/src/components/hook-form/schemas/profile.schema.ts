import { z as zod } from 'zod';
import { PhoneValue } from '@oolio-group/design-ui-react';
import { isValidPhoneNumber } from '@oolio-group/localization/dist/phone';
// ----------------------------------------------------------------------

export type ProfileSchemaType = zod.infer<typeof ProfileSchema>;

export const ProfileSchema = zod
  .object({
    firstName: zod.string().optional(),
    lastName: zod.string().optional(),
    phone: zod
      .custom<PhoneValue>()
      .refine(data => !!data?.phoneNumber, {
        message: 'Required',
      })
      .refine(
        data => isValidPhoneNumber(data?.phoneNumber, data?.country?.code),
        {
          message: 'Invalid',
        },
      ),
    email: zod
      .string()
      .min(1, { message: 'Required' })
      .email({ message: 'Invalid' }),
    postalCode: zod.string().optional(),
    dob: zod.union([zod.date(), zod.number(), zod.string()]).optional(),
    marketing: zod.string(),
    preferences: zod
      .object({
        marketingEmails: zod.boolean(),
      })
      .optional(),
  })
  .superRefine((data, ctx) => {
    if (!data.firstName && !data.lastName) {
      ctx.addIssue({
        code: zod.ZodIssueCode.custom,
        message: 'Required',
        path: ['firstName'],
      });
      ctx.addIssue({
        code: zod.ZodIssueCode.custom,
        message: 'Required',
        path: ['lastName'],
      });
    }
  });
