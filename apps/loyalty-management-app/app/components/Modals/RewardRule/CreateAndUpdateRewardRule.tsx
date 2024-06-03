import {
  InputText,
  InputWithSelect,
  Select,
} from '@oolio-group/design-ui-react';
import { Controller, useFormContext } from 'react-hook-form';
import { AMOUNT_TYPE, CURRENCY } from '~/constants/common';
import { Program, AmountType, RewardRule, RewardType } from '~/models';
import SelectMultiple from '~/components/Select/SelectMultiple';

const REWARD_TYPE_OPTIONS = [
  {
    label: 'Order Discount',
    value: RewardType.DISCOUNT_ENTIRE_SALE,
  },
  {
    label: 'Product Discount',
    value: RewardType.DISCOUNT_PRODUCT,
  },
  {
    label: 'Category Discount',
    value: RewardType.DISCOUNT_CATEGORY,
  },
  {
    label: 'Free Item',
    value: RewardType.DISCOUNT_FREE_ITEM,
  },
];

interface Props {
  onCreateAndUpdate: (data: RewardRule) => void;
  allLocations: { value: string; label: string }[];
  program: Program;
  reference: React.RefObject<HTMLFormElement>;
  ruleType?: RewardType;
}

export default function CreateAndUpdateRewardRule(props: Props) {
  const { allLocations, onCreateAndUpdate, reference, ruleType, program } =
    props;
  const {
    control,
    handleSubmit,
    watch,
    formState: { errors },
  } = useFormContext<RewardRule>();

  const discountOption = watch('payload.discountAmount.type');

  return (
    <>
      <form
        data-test-id="form-create-or-update-reward-rule"
        ref={reference}
        onSubmit={handleSubmit(onCreateAndUpdate)}
      >
        <div className="formRow">
          <Controller
            name="name"
            control={control}
            render={({ field, fieldState }) => (
              <InputText
                {...field}
                title="Name"
                errorMessage={fieldState.error?.message}
                containerStyles="inputHalf"
                placeholder="Enter name..."
                data-test-id="input-rule-name"
                maxLength={200}
              />
            )}
          />
          <Controller
            name="locations"
            control={control}
            render={({ field, fieldState }) => (
              <SelectMultiple
                {...field}
                id="location"
                title="Location"
                containerStyles="inputHalf"
                errorMessage={fieldState.error?.message}
                selectedOptions={field?.value}
                options={allLocations}
                placeholder="Select locations..."
                data-test-id="select-rule-location"
                selectAllLabel="All Locations"
              />
            )}
          />
        </div>
        <div className="formRow">
          <Controller
            name="rewardType"
            control={control}
            render={({ field, fieldState }) => (
              <Select
                {...field}
                id="reward-type"
                title="Reward Type"
                containerStyles="inputHalf"
                errorMessage={fieldState.error?.message}
                options={REWARD_TYPE_OPTIONS}
                data-test-id="select-rule-type"
              />
            )}
          />
          <Controller
            name={'pointsRequired'}
            control={control}
            render={({ field, fieldState }) => (
              <InputText
                {...field}
                value={(field.value || 0)?.toString()}
                numericOnly
                title="Redemption Value"
                label={program.pluralTerm}
                errorMessage={fieldState.error?.message}
                containerStyles="inputHalf"
                onChange={e => {
                  field.onChange(parseInt(e.target.value));
                }}
                data-test-id="input-points-required"
                maxLength={8}
              />
            )}
          />
        </div>
        {ruleType !== RewardType.DISCOUNT_FREE_ITEM && (
          <div className="formRow">
            <Controller
              name="payload.discountAmount"
              defaultValue={{
                type: discountOption || AmountType.PERCENTAGE,
                amount: 0,
              }}
              control={control}
              render={({ field }) => {
                const amountErrorMessage =
                  errors?.payload?.discountAmount?.amount?.message;

                return (
                  <InputWithSelect
                    {...field}
                    options={AMOUNT_TYPE}
                    selectedOption={field.value.type}
                    // eslint-disable-next-line @typescript-eslint/no-unused-vars
                    onChangeOption={(value, _position) => {
                      field.onChange({ ...field.value, type: value });
                    }}
                    value={(field.value.amount || 0).toString()}
                    numericOnly
                    id="text-input"
                    title="Discount"
                    errorMessage={amountErrorMessage}
                    containerStyles="inputHalf"
                    placeholder="Enter amount..."
                    onChange={e => {
                      field.onChange({
                        ...field.value,
                        amount: parseInt(e.target.value),
                      });
                    }}
                    data-test-id="input-amount-spent"
                    maxLength={
                      field.value.type === AmountType.PERCENTAGE ? 3 : 8
                    }
                  />
                );
              }}
            />
            <div className="formRow">
              <Controller
                name="maximumDiscount"
                control={control}
                render={({ field, fieldState }) => (
                  <InputText
                    {...field}
                    value={(field.value || 0).toString()}
                    numericOnly
                    title="Maximum Discount"
                    label={CURRENCY.Dollar}
                    errorMessage={fieldState.error?.message}
                    containerStyles="inputHalf"
                    placeholder="Enter amount..."
                    defaultValue={0}
                    onChange={e => {
                      field.onChange(parseInt(e.target.value));
                    }}
                    data-test-id="input-maximum-discount"
                    maxLength={8}
                  />
                )}
              />
            </div>
          </div>
        )}
      </form>
    </>
  );
}
