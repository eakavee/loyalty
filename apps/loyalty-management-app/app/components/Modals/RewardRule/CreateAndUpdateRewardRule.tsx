import {
  InputText,
  InputWithSelect,
  Select,
} from '@oolio-group/design-ui-react';
import { Controller, useFormContext } from 'react-hook-form';
import { AMOUNT_TYPE, CURRENCY } from '~/constants/common';
import { Program, AmountType, RewardRule, RewardType } from '~/models';
import SelectMultiple from '~/components/Select/SelectMultiple';
import { formatToDigitsStr } from '~/utils/common';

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
  isEventBased: boolean;
}

export default function CreateAndUpdateRewardRule(props: Props) {
  const {
    allLocations,
    onCreateAndUpdate,
    reference,
    ruleType,
    program,
    isEventBased,
  } = props;
  const {
    control,
    handleSubmit,
    formState: { errors },
  } = useFormContext<RewardRule>();

  //TODO: move the form to the parent component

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
            name="description"
            control={control}
            render={({ field, fieldState }) => (
              <InputText
                {...field}
                id="description"
                title="Description"
                errorMessage={fieldState.error?.message}
                containerStyles="inputFluid"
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
          {!isEventBased && (
            <Controller
              name={'pointsRequired'}
              control={control}
              render={({ field, fieldState }) => (
                <InputText
                  {...field}
                  value={isNaN(field.value) ? '' : field.value?.toString()}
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
          )}
        </div>
        {ruleType !== RewardType.DISCOUNT_FREE_ITEM && (
          <div className="formRow">
            <Controller
              name="payload.discountAmount"
              control={control}
              defaultValue={{ type: AmountType.PERCENTAGE, amount: 0 }}
              render={({ field }) => {
                const amountErrorMessage =
                  errors?.payload?.discountAmount?.amount?.message;

                return (
                  <InputWithSelect
                    {...field}
                    options={AMOUNT_TYPE}
                    selectedOption={field.value?.type || AmountType.PERCENTAGE}
                    // eslint-disable-next-line @typescript-eslint/no-unused-vars
                    onChangeOption={(value, _position) => {
                      field.onChange({ ...field.value, type: value });
                    }}
                    value={
                      field.value === undefined || isNaN(field?.value.amount)
                        ? ''
                        : field.value?.amount.toString()
                    }
                    title="Discount"
                    errorMessage={amountErrorMessage}
                    containerStyles="inputHalf"
                    placeholder="Enter amount..."
                    onChange={e => {
                      field.onChange({
                        ...field.value,
                        amount:
                          field?.value?.type === AmountType.FLAT
                            ? formatToDigitsStr(e.target.value, false)
                            : formatToDigitsStr(e.target.value, false, 3, 0),
                      });
                    }}
                    data-test-id="input-amount-spent"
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
                    value={isNaN(field.value) ? '' : field.value?.toString()}
                    numericOnly
                    title="Maximum Discount"
                    label={CURRENCY.Dollar}
                    errorMessage={fieldState.error?.message}
                    containerStyles="inputHalf"
                    placeholder="Enter amount..."
                    defaultValue={0}
                    onChange={e => {
                      const value = e.target.value;
                      if (value === '') {
                        field.onChange(null); // Set to null if the input is empty
                      } else {
                        const parsedValue = parseInt(value);
                        if (!isNaN(parsedValue)) {
                          field.onChange(parsedValue); // Update if valid number
                        }
                      }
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
