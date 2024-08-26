import { z as zod } from 'zod';
import { PhoneValue } from '@oolio-group/design-ui-react';
import { isValidPhoneNumber } from '@oolio-group/localization/dist/phone';
// ----------------------------------------------------------------------
export type EnrolmentSchemaType = zod.infer<typeof EnrolmentSchema>;

export const EnrolmentSchema = zod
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
