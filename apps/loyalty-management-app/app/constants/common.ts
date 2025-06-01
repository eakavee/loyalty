export enum CURRENCY {
  Dollar = '$',
}

export const AMOUNT_TYPE = [
  {
    label: '%',
    value: 'PERCENTAGE',
  },
  { label: CURRENCY.Dollar, value: 'FLAT' },
];

export const ALL_OPTIONS = 'ALL_OPTIONS';

export enum BULK_CHANGE_ID {
  assignGroups = 'assignGroups',
}

export enum CREATE_ID {
  createMember = 'createMember',
  createGroup = 'createGroup',
}

export enum EXPORT_ID {
  exportMembers = 'exportMembers',
}

export const BULK_CHANGE_MENU_ACTIONS = [
  {
    id: BULK_CHANGE_ID.assignGroups,
    label: 'Bulk Extend/Replace Groups',
    modalTitle: 'Bulk Extend/Replace Groups',
    header: {
      title: 'Manage Group Assignments',
      description: 'Extend or replace groups for the selected customers.',
      verifyMessage:
        'After verifying your [m] selected customers, you will update their group assignments:',
    },
    content: {
      title: 'Available Groups',
      hint: 'Select groups to extend or replace for the selected customers.',
    },
  },
];

export const CREATE_ACTIONS = [
  {
    id: CREATE_ID.createMember,
    label: 'Create Member',
  },
  {
    id: CREATE_ID.createGroup,
    label: 'Create Group',
  },
];

export const EXPORT_ACTIONS = [
  {
    id: EXPORT_ID.exportMembers,
    label: 'Export Members',
  },
];
