import { LOYALTY_SERVICE_HOST } from '~/config/config.server';
import { MemberGroupInput } from '~/models/memberGroup';

export const createMemberGroup = async (
  orgId: string,
  memberGroup: MemberGroupInput,
) => {
  const response = await fetch(
    `${LOYALTY_SERVICE_HOST}/organization/${orgId}/members/groups/membership/extend`,
    {
      method: 'POST',
      body: JSON.stringify(memberGroup),
      headers: {
        'Content-Type': 'application/json',
      },
    },
  );

  return response.json() as Promise<MemberGroupInput[]>;
};

export const deleteMemberGroup = async (
  orgId: string,
  memberGroup: MemberGroupInput,
) => {
  console.log('Deleting member group:', memberGroup);
  const response = await fetch(
    `${LOYALTY_SERVICE_HOST}/organization/${orgId}/members/groups/membership/replace`,
    {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
      },
      body: JSON.stringify(memberGroup),
    },
  );

  return response.json() as Promise<MemberGroupInput[]>;
};
