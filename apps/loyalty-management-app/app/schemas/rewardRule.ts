import * as yup from 'yup';
import { AmountType, EventType, RewardType } from '~/models/reward-rules';

const schema = yup.object({
  name: yup.string().required('Name is required'),
  locations: yup.array().required('Location is required').min(1),
  rewardType: yup.string().required('Reward type is required'),
  pointsRequired: yup
    .number()
    .when('eventType', (eventType: EventType, schema) => {
      if (eventType === EventType.NONE) {
        return schema
          .required('Points are required')
          .min(1, 'Must be greater than zero');
      }
      return schema.notRequired();
    }),
  maximumDiscount: yup
    .number()
    .transform((value, originalValue) => (originalValue === '' ? null : value))
    .nullable()
    .notRequired()
    .typeError('Maximum discount must be a number'),
  payload: yup.object().when('rewardType', (rewardType, schema) => {
    if (rewardType.includes(RewardType.DISCOUNT_ENTIRE_SALE)) {
      return schema.shape({
        discountAmount: yup.object().shape({
          type: yup.string().required('Discount type is required'),
          amount: yup
            .number()
            .typeError('Must be a valid number')
            .moreThan(0, 'Must be greater than zero')
            .required('Discount amount is required')
            .when('type', {
              is: AmountType.FLAT,
              then(schema) {
                return schema.test(
                  'maxDigitsAfterDecimal',
                  'Only 2 decimal places are allowed',
                  number => /^\d+(\.\d{1,2})?$/.test(number.toString()),
                );
              },
              otherwise(schema) {
                return schema
                  .integer('Discount Percent must be an integer')
                  .max(100, 'Must not exceed 100.');
              },
            }),
        }),
      });
    } else if (
      rewardType.includes(RewardType.DISCOUNT_PRODUCT) ||
      rewardType.includes(RewardType.DISCOUNT_CATEGORY)
    ) {
      return schema.shape({
        applicableItems: yup
          .array()
          .of(
            yup
              .object()
              .required()
              .default(undefined)
              .shape({
                refId: yup.string().uuid().required('Must enter item id'),
                type: yup.string().required('Must enter item type'),
              }),
          )
          .min(1, 'Must have at least one item'),
        discountAmount: yup.object().shape({
          type: yup.string().required('Discount type is required'),
          amount: yup
            .number()
            .typeError('Must be a valid number')
            .moreThan(0, 'Must be greater than zero')
            .required('Discount amount is required')
            .when('type', {
              is: AmountType.FLAT,
              then(schema) {
                return schema.test(
                  'maxDigitsAfterDecimal',
                  'Only 2 decimal places are allowed',
                  number => /^\d+(\.\d{1,2})?$/.test(number.toString()),
                );
              },
              otherwise(schema) {
                return schema
                  .integer('Discount Percent must be an integer')
                  .max(100, 'Must not exceed 100.');
              },
            }),
        }),
      });
    } else {
      return schema.shape({
        applicableItems: yup
          .array()
          .of(
            yup
              .object()
              .required()
              .default(undefined)
              .shape({
                refId: yup.string().uuid().required('Must enter item id'),
                type: yup.string().required('Must enter item type'),
              }),
          )
          .min(1, 'Must have at least one item'),
        discountAmount: yup.object().shape({
          type: yup.string().required('Discount type is required'),
          amount: yup.number().typeError('Must be a valid number'),
        }),
      });
    }
  }),
  description: yup
    .string()
    .required('Description is required.')
    .max(200, 'Must be less than 200 characters'),
  eventType: yup.string().default('NONE').notRequired(),
  isActive: yup.boolean(),
  maxRedemptionPerOrder: yup.number().notRequired(),
});

export default schema;
