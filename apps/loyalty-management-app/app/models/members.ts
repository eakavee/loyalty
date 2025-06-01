export type Address = {
  line1?: string;
  line2?: string;
  city?: string;
  state?: string;
  suburb?: string;
  postalCode?: string;
  country?: string;
  isoCountryCode?: string;
  extraAddressInfo?: string;
};

export type Preferences = {
  marketingEmails?: boolean;
};

export enum EnrollmentSource {
  BACK_OFFICE = 'BACK_OFFICE',
  POS = 'POS',
  MPOS = 'MPOS',
  KIOSK = 'Kiosk',
  CDS = 'CDS',
  ONLINE_STORE = 'Online Store',
  LOYALTY_APP = 'Loyalty App',
}

export type MemberBalance = {
  availableBalance: number;
  lifeTimeBalance: number;
};

export type Member = {
  id: string;
  firstName: string;
  lastName: string;
  dob?: number;
  email: string;
  phone: string;
  preferredAddress?: Address;
  code: string;
  enrolledThrough: EnrollmentSource;
  enrolledAt: number;
  status: string;
  balance?: MemberBalance;
  createdAt: number;
  updatedAt: number;
  externalId?: string;
  enrolled: boolean;
  preferences?: Preferences;
  groupIds?: Array<string>;
};
