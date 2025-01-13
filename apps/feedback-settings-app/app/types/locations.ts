export interface Location {
  id: string;
  name: string;
  posLocationId: string;
}
export interface OOMResponse<T> {
  success: boolean;
  data: T;
}
