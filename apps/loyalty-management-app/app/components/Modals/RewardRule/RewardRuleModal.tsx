import { yupResolver } from '@hookform/resolvers/yup';
import { Modal } from '@oolio-group/design-ui-react';
import { useEffect, useMemo, useRef, useState } from 'react';
import { FormProvider, useForm } from 'react-hook-form';
import schema from '~/schemas/rewardRule';
import CreateAndUpdateRewardRule from './CreateAndUpdateRewardRule';
import SelectProducts from './SelectProducts';
import { redemptionTypeMap } from '~/constants/rewardRule';
import {
  AmountType,
  EventType,
  Location,
  Program,
  RedemptionType,
  RewardRule,
  RewardType,
} from '~/models';
import { transformData } from '~/utils/common';

interface Props {
  onCreateAndUpdate: (data: RewardRule) => void;
  allLocations: Location[];
  program: Program;
  selectedRule?: RewardRule;
  showModal: boolean;
  onHide: () => void;
  orgId: string;
  isEventBased?: boolean;
  disableEdit?: boolean;
}

export default function RewardRuleModal(props: Props) {
  const {
    onCreateAndUpdate,
    allLocations,
    selectedRule,
    showModal,
    onHide,
    program,
    orgId,
    isEventBased = false,
    disableEdit = false,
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

  useEffect(() => {
    const defaultValues = {
      isActive: true,
      eventType: isEventBased ? EventType.SIGN_UP : EventType.NONE,
      maxRedemptionPerOrder: isEventBased ? 1 : undefined,
      locations: allLocations.map(location => location.posLocationId),
      expiry: selectedRule?.expiry,
    };

    if (selectedRule) {
      methods.reset(selectedRule);
    } else {
      methods.reset(defaultValues);
    }
  }, [methods, selectedRule, isEventBased, allLocations]);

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
          />
        ) : (
          <SelectProducts
            locations={locationOOMIds}
            orgId={orgId}
            isEventBased={isEventBased}
          />
        )}
      </FormProvider>
    </Modal>
  );
}
