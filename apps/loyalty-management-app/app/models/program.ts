import { BaseModel } from './base';

export type Program = BaseModel & {
  name: string;
  description?: string;
  enabled: boolean;
  singularTerm: string;
  pluralTerm: string;
  pageSlug?: string;
};
