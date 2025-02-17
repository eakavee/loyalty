import { useState, useMemo } from 'react';
import {
  DateRange,
  InputText,
  InputWithSelect,
  Select,
  SelectDateRange,
  SelectDate,
} from '@oolio-group/design-ui-react';
import { Controller, useFormContext } from 'react-hook-form';
import { AMOUNT_TYPE, CURRENCY } from '~/constants/common';
import {
  Program,
  AmountType,
  RewardRule,
  RewardType,
  ExpiryOptions,
} from '~/models';
import SelectMultiple from '~/components/Select/SelectMultiple';
import { formatToDigitsStr } from '~/utils/common';
import { SegmentControl } from '@oolio-group/design-ui-react';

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

const TAB_OPTIONS = [
  {
    label: 'Details',
    value: 'DETAILS',
  },
  {
    label: 'Limits',
    value: 'LIMITS',
  },
];

const EXPIRY_PRESETS: Record<
  ExpiryOptions,
  { label: string; value: ExpiryOptions }
> = {
  NO_EXPIRY: {
    label: 'No Expiry',
    value: 'NO_EXPIRY',
  },
  SPECIFIC_DATE: {
    label: 'Specific Date',
    value: 'SPECIFIC_DATE',
  },
  DATE_RANGE: {
    label: 'Date Range',
    value: 'DATE_RANGE',
  },
  BIRTHDAY_MONTH: {
    label: 'Birthday Month',
    value: 'BIRTHDAY_MONTH',
  },
  BIRTHDAY_WEEK: {
    label: 'Birthday Week',
    value: 'BIRTHDAY_WEEK',
  },
  BIRTHDAY_DATE: {
    label: 'On the Birthday',
    value: 'BIRTHDAY_DATE',
  },
};

interface Props {
  onCreateAndUpdate: (data: RewardRule) => void;
  allLocations: { value: string; label: string }[];
  program: Program;
  reference: React.RefObject<HTMLFormElement>;
  ruleType?: RewardType;
  isEventBased: boolean;
  expiryOptions?: Array<ExpiryOptions>;
}

export default function CreateAndUpdateRewardRule(props: Props) {
  const {
    allLocations,
    onCreateAndUpdate,
    reference,
    ruleType,
    program,
    isEventBased,
    expiryOptions = ['NO_EXPIRY', 'SPECIFIC_DATE', 'DATE_RANGE'],
  } = props;
  const {
    control,
    handleSubmit,
    formState: { errors },
    setValue,
    watch,
  } = useFormContext<RewardRule>();
  const [selectedTab, setSelectedTab] = useState<string>('DETAILS');

  const expiryDate = watch('expiry');

  const expiryType = useMemo(() => {
    if (
      (expiryDate?.startDate === undefined || expiryDate?.startDate === null) &&
      expiryDate?.endDate
    ) {
      return 'SPECIFIC_DATE';
    }
    if (expiryDate?.startDate && expiryDate?.endDate) {
      return 'DATE_RANGE';
    }
    return expiryDate?.dynamicOption || expiryOptions[0];
  }, [
    expiryDate?.dynamicOption,
    expiryDate?.endDate,
    expiryDate?.startDate,
    expiryOptions,
  ]);

  const formatTodayString = () => {
    const today = new Date();
    const padZero = (number: number) => number.toString().padStart(2, '0');
    return `${today.getFullYear()}-${padZero(today.getMonth() + 1)}-${padZero(
      today.getDate(),
    )}`; // Format to yyyy-mm-dd
  };

  //TODO: move the form to the parent component

  return (
    <>
      <SegmentControl
        tabs={TAB_OPTIONS}
        selectedTab={selectedTab}
        onClick={tab => setSelectedTab(tab)}
        id="segment-control"
      />
      <form
        data-test-id="form-create-or-update-reward-rule"
        ref={reference}
        onSubmit={handleSubmit(onCreateAndUpdate)}
      >
        {selectedTab === 'DETAILS' && (
          <>
            <div className="formRow" style={{ marginTop: 22 }}>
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
                        selectedOption={
                          field.value?.type || AmountType.PERCENTAGE
                        }
                        onChangeOption={value => {
                          field.onChange({ ...field.value, type: value });
                        }}
                        value={
                          field.value === undefined ||
                          isNaN(field?.value.amount)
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
                                : formatToDigitsStr(
                                    e.target.value,
                                    false,
                                    3,
                                    0,
                                  ),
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
                        value={
                          isNaN(field.value) ? '' : field.value?.toString()
                        }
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
          </>
        )}
        {selectedTab === 'LIMITS' && (
          <>
            <div className="formRow" style={{ marginTop: 22 }}>
              <Controller
                name="minimumSpend"
                control={control}
                render={({ field, fieldState }) => (
                  <InputText
                    {...field}
                    value={
                      !field.value || isNaN(field.value)
                        ? ''
                        : field.value?.toString()
                    }
                    numericOnly
                    title="Minimum Spend"
                    label={CURRENCY.Dollar}
                    errorMessage={fieldState.error?.message}
                    containerStyles="inputHalf"
                    placeholder="0.00"
                    defaultValue={0}
                    onChange={e => {
                      const value = e.target.value;
                      if (value === '') {
                        field.onChange(null);
                      } else {
                        const parsedValue = parseInt(value);
                        if (!isNaN(parsedValue)) {
                          field.onChange(parsedValue);
                        }
                      }
                    }}
                    data-test-id="input-minimum-spend"
                    maxLength={8}
                  />
                )}
              />
              <Controller
                name="maxRedemptionPerOrder"
                control={control}
                render={({ field, fieldState }) => (
                  <InputText
                    {...field}
                    value={
                      !field.value || isNaN(field.value)
                        ? ''
                        : field.value?.toString()
                    }
                    numericOnly
                    title="Redeemable Qty/Order"
                    errorMessage={fieldState.error?.message}
                    containerStyles="inputHalf"
                    placeholder="Enter amount..."
                    defaultValue={0}
                    onChange={e => {
                      const value = e.target.value;
                      if (value === '') {
                        field.onChange(null);
                      } else {
                        const parsedValue = parseInt(value);
                        if (!isNaN(parsedValue)) {
                          field.onChange(parsedValue);
                        }
                      }
                    }}
                    data-test-id="input-maximum-redemption-per-order"
                    maxLength={8}
                  />
                )}
              />
            </div>
            <div className="formRow">
              <Select
                id="expiry-type"
                value={expiryType}
                title="Expiry"
                options={expiryOptions.map(option => EXPIRY_PRESETS[option])}
                containerStyles="inputHalf"
                onChange={value => {
                  switch (value) {
                    case 'NO_EXPIRY':
                      setValue('expiry', undefined);
                      break;
                    case 'SPECIFIC_DATE':
                      setValue('expiry', {
                        startDate: undefined,
                        endDate: new Date().setHours(23, 59, 59, 999),
                      });
                      break;
                    case 'DATE_RANGE':
                      setValue('expiry', {
                        startDate: new Date().setHours(0, 0, 0, 0),
                        endDate: new Date().setHours(23, 59, 59, 999),
                      });
                      break;
                    default:
                      setValue('expiry', {
                        dynamicOption: value as string,
                      });
                  }
                }}
              />

              {expiryType === 'SPECIFIC_DATE' && (
                <Controller
                  name="expiry"
                  control={control}
                  render={({ field, fieldState }) => (
                    <SelectDate
                      {...field}
                      id="expiry-date"
                      errorMessage={fieldState.error?.message}
                      title="Expiry Date"
                      containerStyles="inputHalf"
                      minDate={formatTodayString()}
                      value={
                        field.value?.endDate
                          ? new Date(field.value.endDate)
                          : undefined
                      }
                      onChange={(date: Date) => {
                        field.onChange({
                          startDate: undefined,
                          endDate: new Date(date).setHours(23, 59, 59, 999), // Set end of day for SPECIFIC_DATE
                        });
                      }}
                    />
                  )}
                />
              )}

              {expiryType === 'DATE_RANGE' && (
                <Controller
                  name="expiry"
                  control={control}
                  render={({ field, fieldState }) => (
                    <SelectDateRange
                      {...field}
                      id="expiry-date"
                      errorMessage={fieldState.error?.endDate?.message}
                      title="Expiry Date"
                      containerStyles="inputHalf"
                      minDate={new Date()}
                      value={
                        field.value?.startDate || field.value?.endDate
                          ? {
                              ...(field.value?.startDate && {
                                start: new Date(field.value.startDate),
                              }),
                              ...(field.value?.endDate && {
                                end: new Date(field.value.endDate),
                              }),
                            }
                          : undefined
                      }
                      onChange={(date: DateRange) => {
                        field.onChange({
                          startDate: date.start
                            ? new Date(date.start).setHours(0, 0, 0, 0) // Start of day for range
                            : null,
                          endDate: date.end
                            ? new Date(date.end).setHours(23, 59, 59, 999) // End of day for range
                            : null,
                        });
                      }}
                    />
                  )}
                />
              )}
            </div>
          </>
        )}
      </form>
    </>
  );
}
