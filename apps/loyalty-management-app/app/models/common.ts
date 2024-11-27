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

export interface DateRange {
  startDate?: number;
  endDate?: number;
}
