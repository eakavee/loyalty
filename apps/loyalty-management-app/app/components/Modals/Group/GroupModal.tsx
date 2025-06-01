import { useRef, useState, useEffect } from 'react';
import { useFetcher } from 'react-router';
import {
  Modal,
  InputText,
  showNotification,
} from '@oolio-group/design-ui-react';
import { Controller, useForm } from 'react-hook-form';
import { yupResolver } from '@hookform/resolvers/yup';
import schema from '~/schemas/groups';
import { Group } from '~/models/groups';

// Define possible modal modes
export type GroupModalMode = 'create' | 'update' | 'delete';

interface Props {
  show: boolean;
  onHide: () => void;
  orgId: string;
  mode: GroupModalMode;
  selectedGroup?: Group | null;
  onSuccess?: () => void;
}

export default function GroupModal({
  show,
  onHide,
  orgId,
  mode = 'create',
  selectedGroup = null,
  onSuccess,
}: Props) {
  const formRef = useRef<HTMLFormElement>(null);
  const fetcher = useFetcher();
  const [isSubmitting, setIsSubmitting] = useState(false);

  // Set up form with default values based on mode and selected group
  const { control, handleSubmit, formState, reset } = useForm<Group>({
    resolver: yupResolver(schema),
    mode: 'all',
    defaultValues:
      mode === 'update' && selectedGroup
        ? { ...selectedGroup }
        : { name: '', description: '' },
  });

  // Reset form when modal is opened or mode/selectedGroup changes
  useEffect(() => {
    if (show) {
      if (mode === 'update' && selectedGroup) {
        reset({ ...selectedGroup });
      } else if (mode === 'create') {
        reset({ name: '', description: '' });
      }
    }
  }, [show, mode, selectedGroup, reset]);

  // Handle form submission based on mode
  const handleFormSubmit = (data: Group) => {
    try {
      setIsSubmitting(true);

      if (mode === 'create') {
        fetcher.submit(data, {
          method: 'POST',
          action: `/admin/group/action/create?orgId=${orgId}`,
          encType: 'application/json',
        });
      } else if (mode === 'update' && selectedGroup) {
        fetcher.submit(
          {
            ...data,
            id: selectedGroup.id,
          } as Group,
          {
            method: 'POST',
            action: `/admin/group/${selectedGroup.id}/action/update?orgId=${orgId}`,
            encType: 'application/json',
          },
        );
      } else if (mode === 'delete' && selectedGroup) {
        fetcher.submit(
          {
            id: selectedGroup.id,
          } as Partial<Group>,
          {
            method: 'DELETE',
            action: `/admin/group/${selectedGroup.id}/action/delete?orgId=${orgId}`,
            encType: 'application/json',
          },
        );
      }
      // Let the useEffect handle the response
    } catch (error) {
      setIsSubmitting(false);
      showNotification({
        message: `An error occurred while ${
          mode === 'create'
            ? 'creating'
            : mode === 'update'
            ? 'updating'
            : 'deleting'
        } group!`,
        type: 'toast',
        style: 'negative',
      });
    }
  };

  // Handle responses from fetcher
  useEffect(() => {
    if (isSubmitting && fetcher.state === 'idle') {
      // Submission completed
      if (fetcher.data?.error || fetcher.data?.code) {
        // Check for specific duplication error
        if (fetcher.data?.code === 'DUPLICATED_GROUP') {
          showNotification({
            message:
              fetcher.data.message || 'A group with this name already exists!',
            type: 'toast',
            style: 'negative',
          });
        } else {
          // Generic error occurred
          showNotification({
            message:
              fetcher.data.error ||
              fetcher.data.message ||
              `An error occurred while ${
                mode === 'create'
                  ? 'creating'
                  : mode === 'update'
                  ? 'updating'
                  : 'deleting'
              } group!`,
            type: 'toast',
            style: 'negative',
          });
        }
      } else {
        // Success
        const action =
          mode === 'create'
            ? 'created'
            : mode === 'update'
            ? 'updated'
            : 'deleted';
        showNotification({
          message: `Group ${action} successfully!`,
          type: 'toast',
          style: 'positive',
        });

        // Reset form and close modal
        reset();
        onHide();

        // Call onSuccess callback if provided
        if (onSuccess) {
          onSuccess();
        }
      }
      setIsSubmitting(false);
    }
  }, [
    fetcher.state,
    fetcher.data,
    isSubmitting,
    onSuccess,
    onHide,
    reset,
    mode,
  ]);

  // Determine modal title and action button based on mode
  const getModalTitle = () => {
    switch (mode) {
      case 'create':
        return 'Create Customer Group';
      case 'update':
        return 'Update Customer Group';
      case 'delete':
        return 'Delete Customer Group';
      default:
        return 'Customer Group';
    }
  };

  const getActionButtonLabel = () => {
    switch (mode) {
      case 'create':
        return 'Create';
      case 'update':
        return 'Update';
      case 'delete':
        return 'Delete';
      default:
        return 'Submit';
    }
  };

  const handleDeleteConfirm = () => {
    if (selectedGroup) {
      handleFormSubmit({ id: selectedGroup.id } as Group);
    }
  };

  return (
    <Modal
      id="group-modal"
      title={getModalTitle()}
      type={
        mode === 'create'
          ? 'positive'
          : mode === 'delete'
          ? 'negative'
          : 'neutral'
      }
      show={show}
      onConfirm={{
        label: getActionButtonLabel(),
        action:
          mode === 'delete'
            ? handleDeleteConfirm
            : () => formRef.current?.requestSubmit(),
        disabled:
          mode === 'delete' ? isSubmitting : !formState.isValid || isSubmitting,
        loading: isSubmitting,
      }}
      onDismiss={{
        label: 'Cancel',
        action: () => {
          reset();
          onHide();
        },
      }}
    >
      {mode === 'delete' ? (
        <p>
          Are you sure you want to delete the group{' '}
          <strong>{selectedGroup?.name}</strong>? This action cannot be undone.
        </p>
      ) : (
        <form onSubmit={handleSubmit(handleFormSubmit)} ref={formRef}>
          <div className="formRow">
            <Controller
              name="name"
              control={control}
              render={({ field, fieldState }) => (
                <InputText
                  {...field}
                  title="Name"
                  errorMessage={fieldState.error?.message}
                  containerStyles="inputFluid"
                  placeholder="Enter name..."
                  data-test-id="input-group-name"
                  maxLength={200}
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
                  title="Description"
                  errorMessage={fieldState.error?.message}
                  containerStyles="inputFluid"
                  placeholder="Enter description..."
                  data-test-id="input-group-description"
                  maxLength={200}
                />
              )}
            />
          </div>
        </form>
      )}
    </Modal>
  );
}
