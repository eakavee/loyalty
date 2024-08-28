import { LoyaltyProgram } from '@oolio-group/loyalty-sdk';

export const getProgramUnit = (value: number, program: LoyaltyProgram) => {
  if (Math.abs(value) == 1) {
    return program.singularTerm;
  }
  return program.pluralTerm;
};

export const formatPoints = (points?: number) => {
  return (points || 0) >= 0 ? `+${points}` : points;
};
