import {
  CellActionProps,
  CellInfo,
  CellTextProps,
  Column,
  CellEditableTextProps,
} from '@oolio-group/design-ui-react';
import { Member } from '~/models/members';

interface ColumnProps {
  setEditingInfo: (info: null) => void;
  handleEdit: (
    id: string,
    field: string,
    value: string | string[],
    currentData: Member[],
  ) => void;
  groupOptions: Array<{ value: string; label: string }> | undefined;
  onClickMember: (row: Member) => void;
  currentMemberData: Member[] | undefined;
}

const createEditableTextColumn = (
  id: string,
  label: string,
  key: string,
  handleEdit: ColumnProps['handleEdit'],
  setEditingInfo: ColumnProps['setEditingInfo'],
  currentMemberData: ColumnProps['currentMemberData'],
): Column => ({
  id,
  label,
  key,
  filters: { type: 'text' },
  editable: {
    type: 'text',
    resolve: ({ cell, row }): CellEditableTextProps => {
      const rowId = row.id;
      const originalValue = cell.getValue() as string;

      return {
        value: originalValue,
        onChange: (newValue: string) => {
          const trimmedValue = newValue.trim();
          if (trimmedValue !== originalValue) {
            handleEdit(rowId, key, trimmedValue, currentMemberData || []);
          }
          setEditingInfo(null);
        },
      };
    },
  },
});

export const createMemberColumns = ({
  setEditingInfo,
  handleEdit,
  groupOptions,
  onClickMember,
  currentMemberData,
}: ColumnProps): Column[] => [
  {
    id: 'code',
    label: 'Member Code',
    key: 'code',
    filters: { type: 'text' },
  },
  createEditableTextColumn(
    'firstName',
    'First Name',
    'firstName',
    handleEdit,
    setEditingInfo,
    currentMemberData,
  ),
  createEditableTextColumn(
    'lastName',
    'Last Name',
    'lastName',
    handleEdit,
    setEditingInfo,
    currentMemberData,
  ),
  createEditableTextColumn(
    'phone',
    'Phone',
    'phone',
    handleEdit,
    setEditingInfo,
    currentMemberData,
  ),
  createEditableTextColumn(
    'email',
    'Email',
    'email',
    handleEdit,
    setEditingInfo,
    currentMemberData,
  ),
  {
    id: 'availableBalance',
    label: 'Loyalty Balance',
    key: 'availableBalance',
    filters: { type: 'number' },
  },
  {
    id: 'groupIds',
    label: 'Group',
    key: 'groupIds',
    options: {
      type: 'text',
      allowSorting: true,
      allowGrouping: true,
      resolve: ({ row }: CellInfo): CellTextProps => {
        const groupIds = row.original?.groupIds || [];

        const groupNames = groupIds
          .map((groupId: string | undefined) => {
            const group = groupOptions?.find(g => g.value === groupId);
            return group ? group.label : groupId;
          })
          .filter(Boolean);

        return {
          text: groupNames.join(', '),
        };
      },
    },
    editable: {
      type: 'selectMultiple',
      resolve: ({ row }) => {
        const id = row.id;
        const originalGroupIds = row.original?.groupIds || [];

        return {
          id,
          selectedOptions: originalGroupIds,
          options: groupOptions || [],
          mode: 'inline',
          searchable: true,
          display: 'chips',
          onChange: (values: (string | number)[]) => {
            const stringValues = values.map(v => String(v));
            const hasChanged =
              stringValues.length !== originalGroupIds.length ||
              stringValues.some(val => !originalGroupIds.includes(val));

            if (hasChanged) {
              handleEdit(id, 'groupIds', stringValues, currentMemberData || []);
            }
          },
        };
      },
    },
  },
  {
    id: 'enrolledThrough',
    label: 'Enrolled Through',
    key: 'enrolledThrough',
  },
  {
    id: 'marketingSubscriber',
    label: 'Marketing Subscriber',
    key: 'marketingSubscriber',
  },
  {
    id: 'action',
    key: 'action',
    label: '',
    columnType: 'display',
    options: {
      type: 'action',
      allowHiding: false,
      allowResizing: false,
      resolve: ({ row }: CellInfo): CellActionProps => ({
        icon: 'angle-right',
        color: 'var(--disclosure)',
        onClick: () => onClickMember(row.original),
      }),
    },
  },
];
