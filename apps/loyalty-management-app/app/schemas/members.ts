import * as yup from 'yup';
import { COUNTRIES } from '@oolio-group/design-common';

// Helper function to check if phone is just a country code
const isJustCountryCode = (phone: string | undefined) => {
  if (!phone) return false;
  // Check if it's a valid country code
  const isCountryCode = COUNTRIES.some(
    country => country.callingCode === phone,
  );
  // Check if it has no space (meaning no phone number after the country code)
  const hasSpace = phone.includes(' ');
  return isCountryCode && !hasSpace;
};

const schema = yup.object({
  firstName: yup
    .string()
    .nullable()
    .when('$', function (_, schema) {
      return schema.test({
        name: 'at-least-one-required',
        message:
          'At least one of First Name, Last Name, Email, or Phone is required',
        test: function () {
          const { firstName, lastName, email, phone } = this.parent;
          const isEmpty = (field: string) =>
            field === undefined || field === null || field === '';
          const isPhoneEmpty = isEmpty(phone) || isJustCountryCode(phone);

          // If all fields are empty, this field should be required
          if (
            isEmpty(firstName) &&
            isEmpty(lastName) &&
            isEmpty(email) &&
            isPhoneEmpty
          ) {
            return false;
          }
          return true;
        },
      });
    }),
  lastName: yup
    .string()
    .nullable()
    .when('$', function (_, schema) {
      return schema.test({
        name: 'at-least-one-required',
        message:
          'At least one of First Name, Last Name, Email, or Phone is required',
        test: function () {
          const { firstName, lastName, email, phone } = this.parent as {
            firstName: string;
            lastName: string;
            email: string;
            phone: string;
          };
          const isEmpty = (field: string) =>
            field === undefined || field === null || field === '';
          const isPhoneEmpty = isEmpty(phone) || isJustCountryCode(phone);

          // If all fields are empty, this field should be required
          if (
            isEmpty(firstName) &&
            isEmpty(lastName) &&
            isEmpty(email) &&
            isPhoneEmpty
          ) {
            return false;
          }
          return true;
        },
      });
    }),
  email: yup
    .string()
    .nullable()
    .email('Invalid email format')
    .when('$', function (_, schema) {
      return schema.test({
        name: 'at-least-one-required',
        message:
          'At least one of First Name, Last Name, Email, or Phone is required',
        test: function () {
          const { firstName, lastName, email, phone } = this.parent as {
            firstName: string;
            lastName: string;
            email: string;
            phone: string;
          };
          const isEmpty = (field: string) =>
            field === undefined || field === null || field === '';
          const isPhoneEmpty = isEmpty(phone) || isJustCountryCode(phone);

          // If all fields are empty, this field should be required
          if (
            isEmpty(firstName) &&
            isEmpty(lastName) &&
            isEmpty(email) &&
            isPhoneEmpty
          ) {
            return false;
          }
          return true;
        },
      });
    }),
  phone: yup
    .string()
    .nullable()
    .test('phone-format', 'Invalid phone format', function (value) {
      if (!value) return true;
      // Allow country code only
      if (isJustCountryCode(value)) return true;
      // Check full phone format
      const phoneRegex = /^\+\d{1,4}\s\d+$/;
      return phoneRegex.test(value);
    })
    .when('$', function (_, schema) {
      return schema.test({
        name: 'at-least-one-required',
        message:
          'At least one of First Name, Last Name, Email, or Phone is required',
        test: function () {
          const { firstName, lastName, email, phone } = this.parent as {
            firstName: string;
            lastName: string;
            email: string;
            phone: string;
          };
          const isEmpty = (field: string) =>
            field === undefined || field === null || field === '';
          const isPhoneEmpty = isEmpty(phone) || isJustCountryCode(phone);

          // If all fields are empty, this field should be required
          if (
            isEmpty(firstName) &&
            isEmpty(lastName) &&
            isEmpty(email) &&
            isPhoneEmpty
          ) {
            return false;
          }
          return true;
        },
      });
    }),
  code: yup.string().optional(),
  dob: yup.number().nullable(),
  preferredAddress: yup
    .object({
      line1: yup.string().optional(),
      line2: yup.string().optional(),
      city: yup.string().optional(),
      state: yup.string().optional(),
      suburb: yup.string().optional(),
      postalCode: yup.string().optional(),
      country: yup.string().optional(),
    })
    .optional(),
  balance: yup
    .object({
      availableBalance: yup
        .number()
        .typeError('Must be a valid number')
        .optional(),
      lifeTimeBalance: yup.number().optional(),
    })
    .optional(),
  enrolledThrough: yup.string().optional(),
  enrolledAt: yup.number().nullable(),
  enrolled: yup.boolean().optional(),
  groupIds: yup.array().of(yup.string()).optional(),
});

export default schema;
