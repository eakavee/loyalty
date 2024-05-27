import { LOYALTY_SERVICE_HOST } from '~/config/config.server';
import { Program } from '~/models/program';

export const getLoyaltyProgram = async (orgId: string) => {
  const response = await fetch(
    `${LOYALTY_SERVICE_HOST}/organization/${orgId}/program`,
  );

  if (response.status === 404) {
    // program not created, loyalty is not active
    return null;
  }

  return response.json() as Promise<Program>;
};

export const createLoyaltyProgram = async (orgId: string, program: Program) => {
  const response = await fetch(
    `${LOYALTY_SERVICE_HOST}/organization/${orgId}/program`,
    { method: 'POST', body: JSON.stringify(program) },
  );

  return response.json() as Promise<Program>;
};

export const updateLoyaltyProgram = async (
  orgId: string,
  program: Partial<Program>,
) => {
  const response = await fetch(
    `${LOYALTY_SERVICE_HOST}/organization/${orgId}/program`,
    { method: 'PATCH', body: JSON.stringify(program) },
  );

  return response.json() as Promise<Program>;
};
