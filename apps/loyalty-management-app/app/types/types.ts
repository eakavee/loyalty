import { Group } from '~/models/groups';
import { BULK_CHANGE_ID } from '~/constants/common';
import { TreeNode } from '@oolio-group/design-ui-react';

export interface BulkChangeModalMethods {
  open: (bulkChangeId: BULK_CHANGE_ID, selectAll: boolean) => void;
  close: () => void;
}

export interface GroupTreeNode extends TreeNode {
  data?: Group;
}

export interface FilterState {
  [key: string]: string;
}

export type FilterAction = {
  type: 'SET_FILTER';
  filter: string;
  value: string;
};
