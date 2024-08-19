import { z as zod } from 'zod';
import { PhoneValue } from '@oolio-group/design-ui-react';
import { isValidPhoneNumber } from '@oolio-group/localization/dist/phone';
// ----------------------------------------------------------------------

export const EnrolmentSchema = zod
  .object({
    firstName: zod.string().optional(),
    lastName: zod.string().optional(),
    phone: zod
      .custom<PhoneValue>()
      .refine(data => !!data?.phoneNumber, {
        message: 'Please enter a Phone Number',
      })
      .refine(
        data => isValidPhoneNumber(data?.phoneNumber, data?.country?.code),
        {
          message: 'Invalid Phone Number',
        },
      ),
    email: zod
      .string()
      .email({ message: 'Invalid Email Address' })
      .optional()
      .or(zod.literal('')),
    postalCode: zod.string().optional(),
    dob: zod.union([zod.date(), zod.number(), zod.string()]).optional(),
  })
  .superRefine((data, ctx) => {
    if (!data.firstName && !data.lastName) {
      ctx.addIssue({
        code: zod.ZodIssueCode.custom,
        message: 'Please enter a Name',
        path: ['firstName'],
      });
      ctx.addIssue({
        code: zod.ZodIssueCode.custom,
        message: 'Please enter a Name',
        path: ['lastName'],
      });
    }
  });
