import { yupResolver } from '@hookform/resolvers/yup';
import { Modal } from '@oolio-group/design-ui-react';
import { useEffect, useRef, useState } from 'react';
import { FormProvider, useForm } from 'react-hook-form';
import { EarnBy, EarningRule, PurchaseType } from '~/models/earning-rules';
import schema from '~/schemas/earningRule';
import CreateAndUpdateEarningRule from './CreateAndUpdateEarningRule';
import SelectProducts from './SelectProducts';
import { capitalCase } from 'change-case';
import { Program } from '~/models/program';

interface Props {
  onCreateAndUpdate: (data: EarningRule) => void;
  allLocations: { value: string; label: string }[];
  allProducts: { value: string; label: string }[];
  program: Program;
  selectedRule?: EarningRule;
  showModal: boolean;
  onHide: () => void;
}

export default function EarningRuleModal(props: Props) {
  const {
    onCreateAndUpdate,
    allLocations,
    selectedRule,
    showModal,
    onHide,
    allProducts,
    program,
  } = props;
  const methods = useForm({
    defaultValues: selectedRule as EarningRule,
    resolver: yupResolver(schema),
    mode: 'all',
  });

  useEffect(() => {
    methods.reset(selectedRule || {});
  }, [methods, selectedRule, showModal]);

  const [showSelectionModal, setShowSelectionModal] = useState(false);
  const formRef = useRef<HTMLFormElement>(null);
  const earnBy = methods.watch('earnBy');

  const onHandleDismiss = () => {
    if (!showSelectionModal) {
      onHide();
    } else {
      setShowSelectionModal(false);
    }
  };

  const onHandleConfirm = () => {
    if (!earnBy || earnBy === EarnBy.AMOUNT_SPENT) {
      formRef.current?.dispatchEvent(
        new Event('submit', { cancelable: true, bubbles: true }),
      );
    } else {
      if (showSelectionModal) {
        onCreateAndUpdate(methods.getValues() as EarningRule);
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

  const purchaseType =
    earnBy === EarnBy.PRODUCT_PURCHASE
      ? PurchaseType.PRODUCT
      : PurchaseType.CATEGORY;

  const getConfirmButtonLabel = () => {
    if (showSelectionModal) {
      if (selectedRule) {
        return 'Edit Rule';
      } else {
        return 'Create Rule';
      }
    } else if (!earnBy || earnBy === EarnBy.AMOUNT_SPENT) {
      if (selectedRule) {
        return 'Edit Rule';
      } else {
        return 'Create Rule';
      }
    } else {
      return `Select ${capitalCase(purchaseType)}`;
    }
  };

  return (
    <Modal
      id="earning-rule-modal"
      title={
        !showSelectionModal
          ? 'Earning Rule'
          : `Select Eligible ${capitalCase(purchaseType)}`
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
          <CreateAndUpdateEarningRule
            allLocations={allLocations || []}
            program={program}
            onCreateAndUpdate={onCreateAndUpdate}
            reference={formRef}
            ruleType={earnBy}
          />
        ) : (
          <SelectProducts allProducts={allProducts} />
        )}
      </FormProvider>
    </Modal>
  );
}
