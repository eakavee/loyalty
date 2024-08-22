import { BaseModel } from './base';

export type Program = BaseModel & {
  name: string;
  brandColor?: string;
  logo?: string;
  description?: string;
  enabled: boolean;
  singularTerm: string;
  pluralTerm: string;
  pageSlug?: string;
};
