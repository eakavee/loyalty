export enum Status {
  OK = 'OK',
  BAD_REQUEST = 'Bad Request',
}

interface Error {
  field: string;
  message: string;
}

export interface ApiResponse {
  status: string;
  message: string;
  errors: Array<Error>;
}

export interface OOMResponse<T> {
  success: boolean;
  data: T;
}

export interface Pageable<T> {
  limit: number;
  items: Array<T>;
  nextCursor: string;
}

export type DateRange = {
  startDate?: number;
  endDate?: number;
};

export type ExpiryOption = {
  dynamicOption?: string;
} & DateRange;

export type ExpiryOptions =
  | 'NO_EXPIRY'
  | 'SPECIFIC_DATE'
  | 'DATE_RANGE'
  | 'BIRTHDAY_MONTH'
  | 'BIRTHDAY_WEEK'
  | 'BIRTHDAY_DATE';
