import { Program } from '~/models/program';

export const generateDefaultProgram = () => {
  const result: Program = {
    name: 'Loyalty',
    singularTerm: 'Point',
    pluralTerm: 'Points',
    enabled: true,
  };

  return result;
};

export const getProgramUnit = (value: number, program: Program) => {
  if (Math.abs(value) == 1) {
    return program.singularTerm;
  }
  return program.pluralTerm;
};

export const formatPoints = (points?: number) => {
  return (points || 0) >= 0 ? `+${points}` : points;
};
