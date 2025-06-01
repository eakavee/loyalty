import { LOYALTY_SERVICE_HOST } from '~/config/config.server';
import { Group } from '~/models/groups';

export const getGroups = async (orgId: string) => {
  const response = await fetch(
    `${LOYALTY_SERVICE_HOST}/organization/${orgId}/members/groups`,
  );

  if (response.status === 404) {
    return null;
  }

  return response.json() as Promise<Group[]>;
};

export const getGroupById = async (orgId: string, groupId: string) => {
  const response = await fetch(
    `${LOYALTY_SERVICE_HOST}/organization/${orgId}/members/groups/${groupId}`,
  );

  if (response.status === 404) {
    return null;
  }

  return response.json() as Promise<Group>;
};

export const createGroup = async (orgId: string, group: Group) => {
  const response = await fetch(
    `${LOYALTY_SERVICE_HOST}/organization/${orgId}/members/groups`,
    { method: 'POST', body: JSON.stringify(group) },
  );

  return response.json() as Promise<Group>;
};

export const updateGroupById = async (
  orgId: string,
  groupId: string,
  group: Group,
) => {
  const response = await fetch(
    `${LOYALTY_SERVICE_HOST}/organization/${orgId}/members/groups/${groupId}`,
    { method: 'PATCH', body: JSON.stringify(group) },
  );

  return response.json() as Promise<Group>;
};

export const deleteGroup = async (orgId: string, groupId: string) => {
  const response = await fetch(
    `${LOYALTY_SERVICE_HOST}/organization/${orgId}/members/groups/${groupId}`,
    { method: 'DELETE' },
  );

  if (response.status === 404) {
    return null;
  }

  return response.json() as Promise<Group>;
};
