import { BaseModel } from './base';

export enum GroupType {
  MANUAL = 'MANUAL',
  DYNAMIC = 'DYNAMIC',
}

export type Group = BaseModel & {
  name: string;
  description: string;
};
