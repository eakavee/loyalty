import { yupResolver } from '@hookform/resolvers/yup';
import { Modal } from '@oolio-group/design-ui-react';
import { useEffect, useMemo, useRef, useState } from 'react';
import { FormProvider, useForm } from 'react-hook-form';
import schema from '~/schemas/earningRule';
import CreateAndUpdateEarningRule from './CreateAndUpdateEarningRule';
import SelectProducts from './SelectProducts';
import { capitalCase } from 'change-case';
import { Program } from '~/models/program';
import { transformData } from '~/utils/common';
import { Product, Location, EarnBy, EarningRule, PurchaseType } from '~/models';
import { useProducts } from '~/hooks/useProducts';

interface Props {
  onCreateAndUpdate: (data: EarningRule) => void;
  allLocations: Location[];
  allProducts: Product[];
  program: Program;
  selectedRule?: EarningRule;
  showModal: boolean;
  onHide: () => void;
  orgId: string;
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
    orgId,
  } = props;

  const transformedProductData = transformData(allProducts, 'name', 'posId');
  const transformedLocationData = transformData(
    allLocations,
    'name',
    'posLocationId',
  );

  const methods = useForm({
    defaultValues: selectedRule as EarningRule,
    resolver: yupResolver(schema),
    mode: 'all',
  });

  const locations = methods.watch('locations');

  const locationOOMIds = useMemo(() => {
    return locations?.map(posLocationId => {
      const location = allLocations.find(
        location => location.posLocationId === posLocationId,
      );
      return location?.id as string;
    });
  }, [allLocations, locations]);

  const { data: productsFromLocation, loading } = useProducts(
    locationOOMIds,
    orgId,
  );

  useEffect(() => {
    if (selectedRule) {
      methods.reset(selectedRule || {});
    } else {
      methods.reset({
        locations: allLocations.map(location => location.posLocationId),
      });
    }
  }, [methods, selectedRule, showModal, allLocations]);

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
      methods.trigger().then(() => {
        const errorKeys = Object.keys(methods.formState.errors);
        const hasPayloadError = errorKeys.includes('payload');
        const hasNoErrors = errorKeys.length === 0;
        const hasOnlyPayloadError = errorKeys.length === 1 && hasPayloadError;

        if (hasOnlyPayloadError) {
          setShowSelectionModal(true);
        } else if (hasNoErrors) {
          if (showSelectionModal) {
            onCreateAndUpdate(methods.getValues() as EarningRule);
            setShowSelectionModal(false);
          } else {
            setShowSelectionModal(true);
          }
        }
      });
    }
  };

  const getConfirmButtonLabel = () => {
    if (showSelectionModal || !earnBy || earnBy === EarnBy.AMOUNT_SPENT) {
      return selectedRule ? 'Update Rule' : 'Create Rule';
    }
    switch (earnBy) {
      case EarnBy.PRODUCT_PURCHASE:
        return 'Select Products';
      case EarnBy.CATEGORY_PURCHASE:
        return 'Select Category';
    }
  };

  return (
    <Modal
      id="earning-rule-modal"
      title={
        !showSelectionModal
          ? selectedRule
            ? 'Update Earning Rule'
            : 'Create Earning Rule'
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
      }}
    >
      <FormProvider {...methods}>
        {!showSelectionModal ? (
          <CreateAndUpdateEarningRule
            allLocations={transformedLocationData || []}
            program={program}
            onCreateAndUpdate={onCreateAndUpdate}
            reference={formRef}
            ruleType={earnBy}
          />
        ) : (
          <SelectProducts
            allProducts={productsFromLocation || transformedProductData}
            loading={loading}
          />
        )}
      </FormProvider>
    </Modal>
  );
}
