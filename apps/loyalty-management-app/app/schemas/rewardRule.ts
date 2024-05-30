import * as yup from 'yup';
import { RewardType } from '~/models/reward-rules';

const schema = yup.object({
  name: yup.string().required('Name is required'),
  locations: yup.array().required('Location is required').min(1),
  rewardType: yup.string().required('Reward type is required'),
  pointsRequired: yup
    .number()
    .integer()
    .min(1, 'Must be greater than zero')
    .required('Points is required')
    .typeError('Enter a valid redemption value'),
  maximumDiscount: yup.number().notRequired().typeError(''),
  payload: yup.object().when('rewardType', (rewardType, schema) => {
    if (rewardType.includes(RewardType.DISCOUNT_ENTIRE_SALE)) {
      return schema.shape({
        discountAmount: yup.object().shape({
          type: yup.string().required('Discount type is required'),
          amount: yup
            .number()
            .integer()
            .min(1, 'Must be greater than zero')
            .required('Discount amount is required')
            .typeError('Must be greater than zero'),
        }),
      });
    } else if (
      rewardType.includes(RewardType.DISCOUNT_PRODUCT) ||
      rewardType.includes(RewardType.DISCOUNT_CATEGORY)
    ) {
      return schema.shape({
        applicableItems: yup.array().of(
          yup
            .object()
            .required()
            .default(undefined)
            .shape({
              refId: yup.string().uuid().required('Must enter item id'),
              type: yup.string().required('Must enter item type'),
            }),
        ),
        discountAmount: yup.object().shape({
          type: yup.string().required('Discount type is required'),
          amount: yup
            .number()
            .typeError('Must be a valid number')
            .integer()
            .min(1, 'Must be greater than zero')
            .required('Discount amount is required'),
        }),
      });
    } else {
      return schema.shape({
        applicableItems: yup.array().of(
          yup
            .object()
            .required()
            .default(undefined)
            .shape({
              refId: yup.string().uuid().required('Must enter item id'),
              type: yup.string().required('Must enter item type'),
            }),
        ),
        discountAmount: yup.object().shape({
          type: yup.string().required('Discount type is required'),
          amount: yup.number().typeError('Must be a valid number').integer(),
        }),
      });
    }
  }),
});

export default schema;
