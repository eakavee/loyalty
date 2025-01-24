import { yupResolver } from '@hookform/resolvers/yup';
import { Modal } from '@oolio-group/design-ui-react';
import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { FormProvider, useForm } from 'react-hook-form';
import schema from '~/schemas/rewardRule';
import CreateAndUpdateRewardRule from './CreateAndUpdateRewardRule';
import SelectProducts from './SelectProducts';
import { redemptionTypeMap } from '~/constants/rewardRule';
import {
  AmountType,
  DateRange,
  EventType,
  ExpiryOptions,
  Location,
  Program,
  RedeemableItem,
  RedemptionType,
  RewardRule,
  RewardType,
} from '~/models';
import { transformData, formatEpochToDateString } from '~/utils/common';
import { useProducts } from '~/hooks/useProducts';

interface Props {
  onCreateAndUpdate: (data: RewardRule) => void;
  allLocations: Location[];
  program: Program;
  selectedRule?: RewardRule;
  showModal: boolean;
  onHide: () => void;
  orgId: string;
  eventType?: EventType;
  isEventBased?: boolean;
  disableEdit?: boolean;
  expiryOptions?: Array<ExpiryOptions>;
}

const formatDiscountAmount = (amount: number, amountType: AmountType) => {
  return amountType === AmountType.PERCENTAGE
    ? `${amount ?? 0}%`
    : `$${amount ?? 0}`;
};

const formatMaxDiscount = (maxDiscount: number) => {
  return maxDiscount ? ` (up to $${maxDiscount})` : '';
};

// Optimize product list formatting
const useProductListFormatter = (getProductName: (refId: string) => string) => {
  return useCallback(
    (products: Array<RedeemableItem>) => {
      const productNames = products.map(product =>
        getProductName(product.refId),
      );

      switch (productNames.length) {
        case 0:
          return 'select items';
        case 1:
          return productNames[0];
        case 2:
          return `${productNames[0]} or ${productNames[1]}`;
        default:
          return `${productNames.length} select items`;
      }
    },
    [getProductName],
  );
};

function formatExpirationDate(expiry: DateRange) {
  if (expiry.startDate && expiry.endDate) {
    return ` between ${formatEpochToDateString(
      expiry.startDate,
    )} and ${formatEpochToDateString(expiry.endDate)}`;
  } else if (!expiry.startDate && expiry.endDate) {
    return ` before ${formatEpochToDateString(expiry.endDate)}`;
  }
}

const generateDescription = ({
  rewardType,
  amount,
  amountType,
  maxDiscount,
  products,
  expiry,
  formatProductList,
}: {
  rewardType: RewardType;
  amount: number;
  amountType: AmountType;
  maxDiscount: number;
  products: Array<RedeemableItem>;
  expiry: DateRange | undefined;
  formatProductList: (products: RedeemableItem[]) => string;
}): string => {
  switch (rewardType) {
    case RewardType.DISCOUNT_ENTIRE_SALE:
      return `Get ${formatDiscountAmount(
        amount,
        amountType,
      )} discount${formatMaxDiscount(maxDiscount)} on your order${
        expiry ? ` when redeemed${formatExpirationDate(expiry) || ''}.` : ''
      }`;

    case RewardType.DISCOUNT_PRODUCT:
      return `Get ${formatDiscountAmount(
        amount,
        amountType,
      )} discount on ${formatProductList(products)}${formatMaxDiscount(
        maxDiscount,
      )} ${
        expiry ? `when redeemed${formatExpirationDate(expiry) || ''}.` : ''
      }`;

    case RewardType.DISCOUNT_FREE_ITEM:
      return `Get free ${formatProductList(products)} ${
        expiry ? `when redeemed${formatExpirationDate(expiry) || ''}.` : ''
      }`;

    default:
      return '';
  }
};

export default function RewardRuleModal(props: Props) {
  const {
    onCreateAndUpdate,
    allLocations,
    selectedRule,
    showModal,
    onHide,
    program,
    orgId,
    eventType,
    isEventBased = false,
    disableEdit = false,
    expiryOptions,
  } = props;
  const [showSelectionModal, setShowSelectionModal] = useState(false);
  const formRef = useRef<HTMLFormElement>(null);

  const transformedLocationData = transformData(
    allLocations,
    'name',
    'posLocationId',
  );

  const methods = useForm({
    defaultValues: selectedRule as RewardRule,
    resolver: yupResolver(schema),
    mode: 'all',
  });
  const rewardType = methods.watch('rewardType');
  const locations = methods.watch('locations');
  const locationOOMIds = useMemo(() => {
    return locations?.map(posLocationId => {
      const location = allLocations.find(
        location => location.posLocationId === posLocationId,
      );
      return location?.id as string;
    });
  }, [allLocations, locations]);
  const {
    data: allProducts,
    loading,
    getProductName,
  } = useProducts(locationOOMIds, orgId);
  useEffect(() => {
    const defaultValues = {
      isActive: true,
      eventType: isEventBased ? eventType : EventType.NONE,
      maxRedemptionPerOrder: isEventBased ? 1 : undefined,
      locations: allLocations.map(location => location.posLocationId),
      expiry: selectedRule?.expiry,
    };

    if (selectedRule) {
      methods.reset(selectedRule);
      descriptionRef.current = selectedRule.description || '';
    } else {
      methods.reset(defaultValues);
    }
  }, [methods, selectedRule, eventType, isEventBased, allLocations, showModal]);

  const onHandleDismiss = () => {
    if (!showSelectionModal) {
      onHide();
    } else {
      setShowSelectionModal(false);
    }
  };

  const handleFormSubmit = () => {
    // For free item discount we are setting the payload to have 100% discount amount
    if (rewardType === RewardType.DISCOUNT_FREE_ITEM) {
      const discountAmount = {
        amount: 100,
        type: AmountType.PERCENTAGE,
      };
      methods.setValue('payload.discountAmount', discountAmount);
    }
    const amount = methods.watch('payload.discountAmount.amount');
    methods.setValue(
      'payload.discountAmount.amount',
      parseFloat(amount.toString()),
    );
    onCreateAndUpdate(methods.getValues() as RewardRule);
  };

  //TODO: refactor into a consolidated way to submit the form
  const onHandleConfirm = () => {
    if (!rewardType || rewardType === RewardType.DISCOUNT_ENTIRE_SALE) {
      formRef.current?.requestSubmit();
    } else {
      methods.trigger().then(() => {
        const errorKeys = Object.keys(methods.formState.errors);
        const hasPayloadError = errorKeys.includes('payload');
        const hasNoErrors = errorKeys.length === 0;
        const hasOnlyPayloadError = errorKeys.length === 1 && hasPayloadError;

        if (hasOnlyPayloadError) {
          setShowSelectionModal(true);
        } else if (hasNoErrors) {
          if (showSelectionModal) {
            handleFormSubmit();
            setShowSelectionModal(false);
          } else {
            setShowSelectionModal(true);
          }
        }
      });
    }
  };

  const redemptionType: string = redemptionTypeMap[rewardType];

  const getConfirmButtonLabel = () => {
    if (
      showSelectionModal ||
      !rewardType ||
      rewardType === RewardType.DISCOUNT_ENTIRE_SALE
    ) {
      return selectedRule ? 'Update Reward' : 'Create Reward';
    }
    switch (redemptionType) {
      case RedemptionType.PRODUCT:
        return 'Select Products';
      case RedemptionType.CATEGORY:
        return 'Select Category';
      case RedemptionType.FREE_ITEM:
        return 'Select Free Items';
    }
  };

  const getProductNameFunc = getProductName(allProducts);
  const formatProductList = useProductListFormatter(getProductNameFunc);

  const descriptionRef = useRef('');

  useEffect(() => {
    const subscription = methods.watch(values => {
      // Generate description only if we have all required values
      if (values.rewardType && values.payload) {
        const payloadWithItems =
          'applicableItems' in values.payload
            ? values.payload
            : { applicableItems: [] };

        // Filter out undefined items and ensure each item matches RedeemableItem type
        const products = (payloadWithItems.applicableItems || []).filter(
          (item): item is RedeemableItem =>
            item !== undefined &&
            typeof item.refId === 'string' &&
            typeof item.type === 'string',
        );

        const newDescription = generateDescription({
          rewardType: values.rewardType,
          amount: values.payload?.discountAmount?.amount ?? 0,
          amountType:
            values.payload?.discountAmount?.type ?? AmountType.PERCENTAGE,
          maxDiscount: values.maximumDiscount ?? 0,
          products,
          expiry: values.expiry,
          formatProductList,
        });

        if (newDescription !== descriptionRef.current) {
          descriptionRef.current = newDescription;
          methods.setValue('description', newDescription, {
            shouldDirty: false,
          });
        }
      }
    });

    return () => subscription.unsubscribe();
  }, [methods.watch, formatProductList]);

  return (
    <Modal
      id="reward-rule-modal"
      title={
        !showSelectionModal
          ? selectedRule
            ? 'Update Rewards'
            : 'Create Rewards'
          : `Select Eligible Products`
      }
      show={showModal}
      type={selectedRule ? 'neutral' : 'positive'}
      onDismiss={{
        label: showSelectionModal ? 'Back' : 'Dismiss',
        action: onHandleDismiss,
      }}
      onConfirm={{
        label: getConfirmButtonLabel(),
        action: onHandleConfirm,
        disabled: disableEdit,
      }}
    >
      <FormProvider {...methods}>
        {!showSelectionModal ? (
          <CreateAndUpdateRewardRule
            allLocations={transformedLocationData || []}
            onCreateAndUpdate={onCreateAndUpdate}
            reference={formRef}
            ruleType={rewardType}
            program={program}
            isEventBased={isEventBased}
            expiryOptions={expiryOptions}
          />
        ) : (
          <SelectProducts
            isEventBased={isEventBased}
            allProducts={allProducts}
            loading={loading}
          />
        )}
      </FormProvider>
    </Modal>
  );
}
