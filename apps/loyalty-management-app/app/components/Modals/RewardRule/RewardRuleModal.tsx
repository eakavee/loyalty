import { yupResolver } from '@hookform/resolvers/yup';
import { Modal } from '@oolio-group/design-ui-react';
import { capitalCase } from 'change-case';
import { useEffect, useRef, useState } from 'react';
import { FormProvider, useForm } from 'react-hook-form';
import { AmountType, RewardRule, RewardType } from '~/models/reward-rules';
import schema from '~/schemas/rewardRule';
import CreateAndUpdateRewardRule from './CreateAndUpdateRewardRule';
import SelectProducts from './SelectProducts';
import { redemptionTypeMap } from '~/constants/rewardRule';
import { Program } from '~/models/program';

interface Props {
  onCreateAndUpdate: (data: RewardRule) => void;
  allLocations: { value: string; label: string }[];
  allProducts: { value: string; label: string }[];
  program: Program;
  selectedRule?: RewardRule;
  showModal: boolean;
  onHide: () => void;
}

export default function RewardRuleModal(props: Props) {
  const {
    onCreateAndUpdate,
    allLocations,
    selectedRule,
    showModal,
    onHide,
    allProducts,
    program,
  } = props;
  const [showSelectionModal, setShowSelectionModal] = useState(false);
  const formRef = useRef<HTMLFormElement>(null);

  const methods = useForm({
    defaultValues: selectedRule as RewardRule,
    resolver: yupResolver(schema),
    mode: 'all',
  });
  const rewardType = methods.watch('rewardType');

  useEffect(() => {
    methods.reset(selectedRule || {});
  }, [methods, selectedRule, showModal]);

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
    onCreateAndUpdate(methods.getValues() as RewardRule);
  };

  const onHandleConfirm = () => {
    if (!rewardType || rewardType === RewardType.DISCOUNT_ENTIRE_SALE) {
      formRef.current?.dispatchEvent(
        new Event('submit', { cancelable: true, bubbles: true }),
      );
    } else {
      if (showSelectionModal) {
        handleFormSubmit();
        setShowSelectionModal(false);
      } else {
        methods.trigger().then(() => {
          if (Object.keys(methods.formState.errors).length === 0) {
            setShowSelectionModal(true);
          }
        });
      }
    }
  };

  const redemptionType: string = redemptionTypeMap[rewardType];

  const getConfirmButtonLabel = () => {
    if (showSelectionModal) {
      if (selectedRule) {
        return 'Edit Rule';
      } else {
        return 'Create Rule';
      }
    } else if (!rewardType || rewardType === RewardType.DISCOUNT_ENTIRE_SALE) {
      if (selectedRule) {
        return 'Edit Rule';
      } else {
        return 'Create Rule';
      }
    } else {
      return `Select ${capitalCase(redemptionType)}`;
    }
  };

  return (
    <Modal
      id="reward-rule-modal"
      title={
        !showSelectionModal
          ? 'Reward Rule'
          : `Select Eligible ${capitalCase(redemptionType)}`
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
      }}
    >
      <FormProvider {...methods}>
        {!showSelectionModal ? (
          <CreateAndUpdateRewardRule
            allLocations={allLocations || []}
            onCreateAndUpdate={onCreateAndUpdate}
            reference={formRef}
            ruleType={rewardType}
            program={program}
          />
        ) : (
          <SelectProducts allProducts={allProducts} />
        )}
      </FormProvider>
    </Modal>
  );
}
