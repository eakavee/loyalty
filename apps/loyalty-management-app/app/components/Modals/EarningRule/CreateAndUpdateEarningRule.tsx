import { InputText, InputToggle, Select } from '@oolio-group/design-ui-react';
import { Controller, useFormContext } from 'react-hook-form';
import { CURRENCY } from '~/constants/common';
import { Program, EarnBy, EarningRule } from '~/models';
import SelectMultiple from '~/components/Select/SelectMultiple';
import { formatToDigitsStr } from '~/utils/common';

const EARN_BY_OPTIONS = [
  {
    label: 'Amount Spent',
    value: EarnBy.AMOUNT_SPENT,
  },
  {
    label: 'Product Purchase',
    value: EarnBy.PRODUCT_PURCHASE,
  },
  {
    label: 'Category Purchase',
    value: EarnBy.CATEGORY_PURCHASE,
  },
];
interface Props {
  onCreateAndUpdate: (data: EarningRule) => void;
  allLocations: { value: string; label: string }[];
  program: Program;
  reference: React.RefObject<HTMLFormElement>;
  ruleType?: EarnBy;
}

export default function CreateAndUpdateEarningRule(props: Props) {
  const { allLocations, program, onCreateAndUpdate, reference, ruleType } =
    props;
  const { control, handleSubmit } = useFormContext<EarningRule>();

  return (
    <>
      <form
        data-test-id="form-create-or-update-earning-rule"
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
                data-test-id="select-rule-location"
                placeholder="Select locations..."
                selectAllLabel="All Locations"
              />
            )}
          />
        </div>
        <div className="formRow">
          <Controller
            name="earnBy"
            control={control}
            render={({ field, fieldState }) => (
              <Select
                {...field}
                id="Earn On"
                title="Earn On"
                containerStyles="inputHalf"
                errorMessage={fieldState.error?.message}
                options={EARN_BY_OPTIONS}
                data-test-id="select-rule-type"
              />
            )}
          />
          <Controller
            name={'pointsEarned'}
            control={control}
            render={({ field, fieldState }) => (
              <InputText
                {...field}
                value={
                  field.value === undefined || isNaN(field?.value)
                    ? ''
                    : field.value?.toString()
                }
                numericOnly
                title={
                  ruleType === EarnBy.AMOUNT_SPENT
                    ? `${program.pluralTerm}/Purchase`
                    : `Default ${program.pluralTerm}/Purchase`
                }
                errorMessage={fieldState.error?.message}
                containerStyles="inputHalf"
                placeholder="Enter points..."
                onChange={e => {
                  const value = e.target.value;
                  field.onChange(
                    value === '' ? null : parseInt(e.target.value),
                  );
                }}
                data-test-id="input-points-earned"
                maxLength={8}
              />
            )}
          />
        </div>
        {ruleType === EarnBy.AMOUNT_SPENT && (
          <>
            <div className="formRow">
              <Controller
                name="payload.amountSpent"
                control={control}
                render={({ field, fieldState }) => (
                  <InputText
                    {...field}
                    value={isNaN(field?.value) ? '' : field.value.toString()}
                    title="Amount Spent"
                    label={CURRENCY.Dollar}
                    errorMessage={fieldState.error?.message}
                    containerStyles="inputHalf"
                    placeholder="Enter amount..."
                    onChange={e => {
                      field.onChange(formatToDigitsStr(e.target.value, false));
                    }}
                    data-test-id="input-amount-spent"
                    maxLength={8}
                  />
                )}
              />
            </div>
            <div className="formRow">
              <Controller
                name="payload.includeTaxInAmountSpent"
                control={control}
                render={({ field }) => (
                  <InputToggle
                    id="includeTaxInAmountSpent"
                    state={field.value === true ? 'on' : 'off'}
                    onToggle={() => field.onChange(!field.value)}
                    title="Include Tax in Amount Spent"
                    containerStyles="inputFluid"
                    data-test-id="toggle-include-tax"
                  />
                )}
              />
            </div>
          </>
        )}
      </form>
    </>
  );
}
