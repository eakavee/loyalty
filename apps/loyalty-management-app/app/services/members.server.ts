import { LOYALTY_SERVICE_HOST } from '~/config/config.server';
import { Pageable, RewardRuleList } from '~/models';
import { Activity } from '~/models/activity';
import { Member } from '~/models/members';

type Filters = {
  groups?: string[];
  customerType?: string;
  enrollmentSource?: string;
  marketingSubscriber?: string;
};

export const getPaginatedMembers = async (
  orgId: string,
  cursor: string,
  limit: number,
  query?: string,
  group?: string,
  groupId?: string,
  enrollmentSource?: string,
  marketingSubscriber?: string,
) => {
  const response = await fetch(
    `${LOYALTY_SERVICE_HOST}/organization/${orgId}/members/search?limit=${limit}&cursor=${cursor}&query=${query}&group=${group}&groupId=${groupId}&enrollmentSource=${enrollmentSource}&marketingSubscriber=${marketingSubscriber}`,
  );

  if (response.status === 404) {
    return null;
  }

  return response.json() as Promise<Pageable<Member>>;
};

export const getMemberById = async (orgId: string, memberId: string) => {
  const response = await fetch(
    `${LOYALTY_SERVICE_HOST}/organization/${orgId}/members/${memberId}`,
  );

  if (response.status === 404) {
    return null;
  }

  return response.json() as Promise<Member>;
};

export const updateMemberById = async (
  orgId: string,
  memberId: string,
  member: Partial<Member>,
) => {
  const response = await fetch(
    `${LOYALTY_SERVICE_HOST}/organization/${orgId}/members/${memberId}`,
    { method: 'PATCH', body: JSON.stringify(member) },
  );

  return response.json() as Promise<Member>;
};

export const getMemberAvailableRewards = async (
  orgId: string,
  memberId: string,
) => {
  const response = await fetch(
    `${LOYALTY_SERVICE_HOST}/organization/${orgId}/members/${memberId}/rewards`,
  );

  return response.json() as Promise<RewardRuleList>;
};

export const createMember = async (orgId: string, member: Member) => {
  const response = await fetch(
    `${LOYALTY_SERVICE_HOST}/organization/${orgId}/members`,
    { method: 'POST', body: JSON.stringify(member) },
  );

  return response.json() as Promise<Member>;
};

export const deleteMember = async (orgId: string, memberId: string) => {
  const response = await fetch(
    `${LOYALTY_SERVICE_HOST}/organization/${orgId}/members/${memberId}`,
    { method: 'DELETE' },
  );

  if (response.status === 404) {
    return null;
  }

  return { success: true };
};

export const delistMember = async (
  orgId: string,
  memberId: string,
  member: Member,
) => {
  const response = await fetch(
    `${LOYALTY_SERVICE_HOST}/organization/${orgId}/members/${memberId}/enroll`,
    { method: 'POST', body: JSON.stringify(member) },
  );

  if (response.status === 404) {
    return null;
  }

  return { success: true };
};

export const enrollMember = async (
  orgId: string,
  memberId: string,
  enrollInput: {
    enrolledThrough: string;
    enrolled: boolean;
  },
) => {
  const response = await fetch(
    `${LOYALTY_SERVICE_HOST}/organization/${orgId}/members/${memberId}/enroll`,
    {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
      },
      body: JSON.stringify(enrollInput),
    },
  );

  if (response.status === 404) {
    return null;
  }

  return { success: true };
};

export const getMemberActivity = async (
  orgId: string,
  memberId: string,
  cursor: string,
  limit: number,
) => {
  const response = await fetch(
    `${LOYALTY_SERVICE_HOST}/organization/${orgId}/members/${memberId}/activities?limit=${limit}&cursor=${cursor}`,
  );

  if (response.status === 404) {
    return null;
  }
  return response.json() as Promise<Pageable<Activity>>;
};

// services/members.server.ts
export async function exportMembers(orgId: string, filters: Filters) {
  const response = await fetch(
    `${LOYALTY_SERVICE_HOST}/organization/${orgId}/members/export`,
    {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
      },
      body: JSON.stringify(filters),
    },
  );

  if (!response.ok) {
    throw new Error('Export failed');
  }

  return response.json();
}

export async function getExportJobStatus(orgId: string, jobId: string) {
  const response = await fetch(
    `${LOYALTY_SERVICE_HOST}/organization/${orgId}/members/export/${jobId}`,
    {
      method: 'GET',
    },
  );

  if (!response.ok) {
    throw new Error('Failed to get export status');
  }

  return response.json();
}

export const updateMemberBalance = async (
  orgId: string,
  memberId: string,
  points: {
    points: number;
  },
) => {
  const response = await fetch(
    `${LOYALTY_SERVICE_HOST}/organization/${orgId}/members/${memberId}/balance`,
    { method: 'PATCH', body: JSON.stringify(points) },
  );

  if (response.status === 404) {
    return null;
  }

  return { success: true };
};
