import { yupResolver } from '@hookform/resolvers/yup';
import {
  InputText,
  InputToggle,
  Modal,
  InputPhone,
  showNotification,
} from '@oolio-group/design-ui-react';
import { Controller, useForm } from 'react-hook-form';
import { useRef, useState, useEffect } from 'react';
import { useFetcher } from 'react-router';
import { EnrollmentSource, Member } from '~/models/members';
import schema from '~/schemas/members';
import { parsePhoneString } from '~/utils/phoneParser';

interface Props {
  onHide: (a: boolean) => void;
  showCustomerModal: boolean;
  orgId: string;
  onSuccess?: () => void;
}

export default function CreateCustomerModal(props: Props) {
  const { showCustomerModal, onHide, orgId, onSuccess } = props;
  const formRef = useRef<HTMLFormElement>(null);
  const fetcher = useFetcher();
  const [isSubmitting, setIsSubmitting] = useState(false);

  const { control, handleSubmit, setValue, reset, formState } = useForm<Member>(
    {
      resolver: yupResolver(schema),
      mode: 'all',
      defaultValues: {
        firstName: '',
        lastName: '',
        email: '',
        phone: '',
        enrolled: false,
      },
    },
  );

  // Reset form when modal is opened
  useEffect(() => {
    if (showCustomerModal) {
      reset({
        firstName: '',
        lastName: '',
        email: '',
        phone: '',
        enrolled: false,
      });
    }
  }, [showCustomerModal, reset]);

  // Handle form submission
  const handleFormSubmit = (data: Member) => {
    try {
      setIsSubmitting(true);

      fetcher.submit(data, {
        method: 'POST',
        action: `/admin/members/action/create?orgId=${orgId}`,
        encType: 'application/json',
      });
      // Let the useEffect handle the response
    } catch (error) {
      setIsSubmitting(false);
      showNotification({
        message: 'An error occurred while creating customer!',
        type: 'toast',
        style: 'negative',
      });
    }
  };

  // Handle responses from fetcher
  useEffect(() => {
    if (isSubmitting && fetcher.state === 'idle') {
      // Submission completed
      if (fetcher.data?.error) {
        // Check for specific duplication error
        if (fetcher.data?.code === 'DUPLICATE_CUSTOMER') {
          showNotification({
            message:
              fetcher.data.message ||
              'A customer with this email already exists!',
            type: 'toast',
            style: 'negative',
          });
        } else {
          // Generic error occurred
          showNotification({
            message:
              fetcher.data.error ||
              fetcher.data.message ||
              'An error occurred while creating customer!',
            type: 'toast',
            style: 'negative',
          });
        }
      } else {
        // Success
        showNotification({
          message: 'Customer created successfully!',
          type: 'toast',
          style: 'positive',
        });

        // Reset form and close modal
        reset();
        onHide(false);

        // Call onSuccess callback if provided
        if (onSuccess) {
          onSuccess();
        }
      }
      setIsSubmitting(false);
    }
  }, [fetcher.state, fetcher.data, isSubmitting, onSuccess, onHide, reset]);

  const handleDismiss = () => {
    reset();
    onHide(false);
  };

  return (
    <Modal
      id="create-customer-modal"
      title="Create Customer"
      show={showCustomerModal}
      onDismiss={{
        label: 'Cancel',
        action: handleDismiss,
      }}
      onConfirm={{
        label: 'Create',
        action: () => formRef.current?.requestSubmit(),
        disabled: !formState.isValid || isSubmitting,
        loading: isSubmitting,
      }}
    >
      <form onSubmit={handleSubmit(handleFormSubmit)} ref={formRef}>
        <div className="formRow">
          <Controller
            name="firstName"
            control={control}
            render={({ field, fieldState }) => (
              <InputText
                {...field}
                title="First Name"
                errorMessage={fieldState.error?.message}
                containerStyles="inputHalf"
                placeholder="Enter first name..."
                data-test-id="input-customer-first-name"
                maxLength={200}
              />
            )}
          />
          <Controller
            name="lastName"
            control={control}
            render={({ field, fieldState }) => (
              <InputText
                {...field}
                title="Last Name"
                errorMessage={fieldState.error?.message}
                containerStyles="inputHalf"
                placeholder="Enter last name..."
                data-test-id="input-customer-last-name"
                maxLength={200}
              />
            )}
          />
        </div>
        <div className="formRow">
          <Controller
            name="phone"
            control={control}
            render={({ field, fieldState }) => {
              // Parse the phone string if it exists
              const phoneValue = parsePhoneString(field.value || '');

              return (
                <InputPhone
                  title="Phone"
                  errorMessage={fieldState.error?.message}
                  containerStyles="inputHalf"
                  placeholder="Enter phone..."
                  data-test-id="input-customer-phone"
                  value={phoneValue}
                  onChange={newPhoneValue => {
                    // Handle different scenarios
                    if (newPhoneValue && newPhoneValue.country) {
                      if (newPhoneValue.phoneNumber) {
                        // Both country and phone number exist
                        const combinedPhone = `${newPhoneValue.country.callingCode} ${newPhoneValue.phoneNumber}`;
                        field.onChange(combinedPhone);
                      } else {
                        // Only country exists (just the country code without a number)
                        field.onChange(newPhoneValue.country.callingCode);
                      }
                    } else {
                      // No country or phone value
                      field.onChange('');
                    }
                  }}
                />
              );
            }}
          />
          <Controller
            name="email"
            control={control}
            render={({ field, fieldState }) => (
              <InputText
                {...field}
                title="Email"
                errorMessage={fieldState.error?.message}
                containerStyles="inputHalf"
                placeholder="Enter email..."
                data-test-id="input-customer-email"
                maxLength={200}
              />
            )}
          />
        </div>
        <Controller
          name="enrolled"
          control={control}
          render={({ field }) => (
            <InputToggle
              id="customer-enrolled"
              state={field.value ? 'on' : 'off'}
              subtitle="When enabled, customers are enrolled to your loyalty program allowing them to earn points and redeem rewards."
              type={'switch'}
              onToggle={() => {
                const newValue = !field.value;
                field.onChange(newValue);

                // Set enrollmentSource to 'BACK_OFFICE' when enabled
                if (newValue) {
                  setValue('enrolledThrough', EnrollmentSource.BACK_OFFICE);
                }
              }}
              title="Enrol to Loyalty Program"
            />
          )}
        />
      </form>
    </Modal>
  );
}
