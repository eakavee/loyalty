export type MemberGroupInput = {
  assignGroup: {
    groupId: string;
    memberId?: string;
  }[];
  selectAll?: boolean;
};
