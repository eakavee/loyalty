import {
  Message,
  Modal,
  Select,
  SelectMultiple,
  showNotification,
} from '@oolio-group/design-ui-react';
import {
  useState,
  forwardRef,
  useImperativeHandle,
  useEffect,
  useCallback,
} from 'react';
import { useFetcher } from 'react-router';
import { BulkChangeModalMethods } from '~/types/types';
import { BULK_CHANGE_ID } from '~/constants/common';
import { MemberGroupInput } from '~/models/memberGroup';
import styles from './BulkAction.module.css';

interface Props {
  orgId: string;
  selectedCustomerIds: string[];
  groups:
    | {
        value: string;
        label: string;
      }[]
    | undefined;
  onActionComplete: () => void;
}

const getNotificationMessage = (
  actionType: string,
  selectedGroups: string[],
  selectAllCustomers: boolean,
  selectedCustomerIds: string[],
  isNoneSelected: boolean,
) => {
  const groupText = selectedGroups.length === 1 ? 'group' : 'groups';
  const memberText = selectedCustomerIds.length === 1 ? 'member' : 'members';

  let message;

  if (actionType === 'EXTEND') {
    if (selectAllCustomers) {
      message = `All customers added to ${selectedGroups.length} ${groupText}`;
    } else {
      message = `${selectedCustomerIds.length} ${memberText} added to ${selectedGroups.length} ${groupText}`;
    }
  } else {
    // REPLACE
    if (isNoneSelected) {
      if (selectAllCustomers) {
        message = `All customers removed from all groups`;
      } else {
        message = `${selectedCustomerIds.length} ${memberText} removed from all groups`;
      }
    } else {
      if (selectAllCustomers) {
        message = `All customers' groups replaced with ${selectedGroups.length} ${groupText}`;
      } else {
        message = `${selectedCustomerIds.length} ${memberText}' groups replaced with ${selectedGroups.length} ${groupText}`;
      }
    }
  }

  return message;
};

export const BulkActionModal = forwardRef<BulkChangeModalMethods, Props>(
  ({ selectedCustomerIds, groups, orgId, onActionComplete }, ref) => {
    const [isOpen, setIsOpen] = useState(false);
    const [isSubmitting, setIsSubmitting] = useState(false);
    const [, setCurrentBulkChangeId] = useState<BULK_CHANGE_ID | null>(null);
    const [selectAllCustomers, setSelectAllCustomers] = useState(false);
    const [selectedGroups, setSelectedGroups] = useState<string[]>([]);
    const [actionType, setActionType] = useState<'EXTEND' | 'REPLACE'>(
      'EXTEND',
    );
    const [isNoneSelected, setIsNoneSelected] = useState(false);

    const handleClose = useCallback(() => {
      setIsOpen(false);
      setCurrentBulkChangeId(null);
      setSelectedGroups([]);
      setActionType('EXTEND');
      setIsSubmitting(false);
      setIsNoneSelected(false);
      onActionComplete();
    }, [onActionComplete]);

    const fetcher = useFetcher();

    useEffect(() => {
      if (isSubmitting && fetcher.state === 'idle') {
        // Submission completed
        if (fetcher.data?.error) {
          // Error occurred
          showNotification({
            message:
              fetcher.data.error || 'An error occurred while updating groups',
            type: 'toast',
            style: 'negative',
          });
        } else {
          const message = getNotificationMessage(
            actionType,
            selectedGroups,
            selectAllCustomers,
            selectedCustomerIds,
            isNoneSelected,
          );
          showNotification({
            message,
            type: 'toast',
            style: 'positive',
          });
        }
        setIsSubmitting(false);
        // Close modal on success
        if (!fetcher.data?.error) {
          handleClose();
        }
      }
    }, [
      fetcher.state,
      fetcher.data,
      isSubmitting,
      actionType,
      selectedGroups.length,
      selectedCustomerIds.length,
      selectAllCustomers,
      isNoneSelected,
      handleClose,
    ]);

    useImperativeHandle(ref, () => ({
      open: (bulkChangeId: BULK_CHANGE_ID, selectAll = false) => {
        setCurrentBulkChangeId(bulkChangeId);
        setIsOpen(true);

        // Only set selectAllCustomers to true if explicitly told to do so
        setSelectAllCustomers(selectAll);
      },
      close: () => {
        setIsOpen(false);
        setCurrentBulkChangeId(null);
        // Reset state when closing
        setSelectedGroups([]);
        setActionType('EXTEND');
        setSelectAllCustomers(false); // Reset the toggle
        setIsNoneSelected(false);
        onActionComplete();
      },
    }));

    // Function to generate MemberGroupInput model
    // Update your generateMemberGroupInput function in the frontend
    const generateMemberGroupInput = (): MemberGroupInput => {
      if (selectAllCustomers) {
        // When selecting all customers
        if (isNoneSelected) {
          // For NONE operation, send a single assignment with empty groupId
          return {
            assignGroup: [
              {
                groupId: '', // Empty groupId indicates NONE operation
              },
            ],
            selectAll: true,
          };
        } else {
          // Normal operation with actual groups
          return {
            assignGroup: selectedGroups.map(groupId => ({
              groupId,
            })),
            selectAll: true,
          };
        }
      } else {
        // When selecting specific customers
        if (isNoneSelected) {
          // For NONE operation, send assignments with empty groupId but include memberIds
          return {
            assignGroup: selectedCustomerIds.map(memberId => ({
              groupId: '',
              memberId,
            })),
            selectAll: false,
          };
        } else {
          // Normal operation - create assignments for each group-member combination
          const assignments = selectedGroups.flatMap(groupId =>
            selectedCustomerIds.map(memberId => ({
              groupId,
              memberId,
            })),
          );

          return {
            assignGroup: assignments,
            selectAll: false,
          };
        }
      }
    };

    // Create the groups options with NONE option for REPLACE
    const getGroupOptions = () => {
      if (!groups) return [];

      if (actionType === 'REPLACE') {
        return [
          { value: 'NONE', label: 'None (Remove all groups)' },
          ...groups,
        ];
      }

      return groups;
    };

    // Handle group selection changes
    const handleGroupSelectionChange = (value: string[]) => {
      if (actionType === 'REPLACE') {
        const hasNone = value.includes('NONE');

        if (hasNone) {
          // If NONE is selected, only keep NONE and clear others
          setSelectedGroups([]);
          setIsNoneSelected(true);
        } else {
          // If NONE is not selected, set the selected groups normally
          setSelectedGroups(value);
          setIsNoneSelected(false);
        }
      } else {
        // For EXTEND, just set normally
        setSelectedGroups(value);
        setIsNoneSelected(false);
      }
    };

    // Reset states when action type changes
    useEffect(() => {
      setSelectedGroups([]);
      setIsNoneSelected(false);
    }, [actionType]);

    const handleAssign = () => {
      if (!isNoneSelected && selectedGroups.length === 0) {
        return;
      }

      const data = generateMemberGroupInput();

      setIsSubmitting(true);

      // Submit to the appropriate action based on actionType
      const action =
        actionType === 'EXTEND'
          ? `/admin/member-group/action/extend?orgId=${orgId}`
          : `/admin/member-group/action/replace?orgId=${orgId}`;

      fetcher.submit(data, {
        method: 'POST',
        action: action,
        encType: 'application/json',
      });
    };

    const isFormValid = () => {
      if (actionType === 'REPLACE' && isNoneSelected) {
        return true; // NONE is a valid selection for REPLACE
      }
      return selectedGroups.length > 0;
    };

    return (
      <Modal
        id="bulk-action-modal"
        title={'Extend/Replace Groups'}
        show={isOpen}
        onConfirm={{
          label: actionType === 'EXTEND' ? 'Extend' : 'Replace',
          action: () => {
            handleAssign();
          },
          disabled:
            fetcher.state === 'submitting' || isSubmitting || !isFormValid(),
        }}
        onDismiss={{
          label: 'Dismiss',
          action: () => {
            handleClose();
          },
        }}
      >
        <div className={styles.container}>
          <div className={styles.section}>
            <label className={styles.label} htmlFor="select-action">
              Action
            </label>
            <Select
              id="select-action"
              value={actionType}
              onChange={value => setActionType(value as 'EXTEND' | 'REPLACE')}
              options={[
                {
                  label: 'Extend',
                  value: 'EXTEND',
                },
                {
                  label: 'Replace',
                  value: 'REPLACE',
                },
              ]}
              placeholder="Select action..."
            />
          </div>

          {groups && (
            <div className={styles.section}>
              <label className={styles.label} htmlFor="select-groups">
                Groups
              </label>
              <div className={styles.selectWrapper}>
                <SelectMultiple
                  id="select-groups"
                  options={getGroupOptions()}
                  selectedOptions={isNoneSelected ? ['NONE'] : selectedGroups}
                  onChange={value =>
                    handleGroupSelectionChange(value as string[])
                  }
                  placeholder="Select groups..."
                />
              </div>
            </div>
          )}

          {!isFormValid() && (
            <Message
              id="no-group-selected"
              type="negative"
              message={
                actionType === 'REPLACE'
                  ? "Please select groups to replace with, or select 'None' to remove all groups"
                  : 'Please select at least one group to continue'
              }
            />
          )}

          {actionType === 'REPLACE' && isNoneSelected && (
            <Message
              id="none-selected-info"
              type="neutral"
              message="This will remove all group associations for the selected members"
            />
          )}
        </div>
      </Modal>
    );
  },
);

BulkActionModal.displayName = 'BulkActionModal';
export default BulkActionModal;
