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
