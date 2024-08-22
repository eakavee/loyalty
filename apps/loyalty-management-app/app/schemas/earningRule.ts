import * as yup from 'yup';
import { EarnBy } from '~/models/earning-rules';

const schema = yup.object({
  name: yup.string().required('Name is required'),
  locations: yup.array().required('Location is required').min(1),
  earnBy: yup.string().required('Earn By is required'),
  pointsEarned: yup
    .number()
    .moreThan(0, 'Must be greater than zero')
    .when('earnBy', {
      is: EarnBy.AMOUNT_SPENT,
      then(schema) {
        return schema.required('Points earned is required');
      },
      otherwise(schema) {
        return schema.notRequired();
      },
    })
    .positive('Points earned cannot be negative')
    .typeError(''),
  payload: yup.object().when('earnBy', {
    is: EarnBy.AMOUNT_SPENT,
    then: schema =>
      schema.shape({
        amountSpent: yup
          .number()
          .typeError('Must be a valid number')
          .moreThan(0, 'Must be greater than zero')
          .required('Amount spent is required')
          .typeError('Must be a valid number')
          .test(
            'maxDigitsAfterDecimal',
            'Only 2 decimal places are allowed',
            number => /^\d+(\.\d{1,2})?$/.test(number.toString()),
          ),
        includeTaxInAmountSpent: yup.bool().default(false),
      }),
    otherwise: schema =>
      schema
        .shape({
          applicableItems: yup
            .array()
            .of(
              yup
                .object()
                .required()
                .shape({
                  refId: yup.string().uuid().required('Must enter item id'),
                  type: yup.string().required('Must enter item type'),
                  pointsEarned: yup
                    .number()
                    .integer()
                    .positive('Points earned cannot be negative')
                    .min(1, 'Points earned is required')
                    .typeError('Must be a valid number'),
                }),
            )
            .min(1, 'Must have at least one item'),
        })
        .default(undefined),
  }),
});

export default schema;
