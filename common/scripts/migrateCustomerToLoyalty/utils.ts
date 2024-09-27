import { CustomerModel } from '@oolio-group/dal';

const getSearchableString = (customer: CustomerModel) => {
  const firstName = customer.firstName.toLowerCase();
  const lastName = customer.lastName.toLowerCase();
  const email = customer.email?.toLowerCase();
  const phoneNumber = customer.phone ? ` ${customer.phone}` : '';

  return `${firstName}${lastName} ${lastName}${firstName} ${email} ${phoneNumber}`;
};

const generateUniqueCode = (): string => {
  const max = 9999999999;

  const code = Math.floor(Math.random() * max);
  return `LY${code.toString().padStart(10, '0')}`;
};

export const mapCustomerToLoyaltyMember = (customer: CustomerModel) => {
  const COUNTRY_CODE = '+61';
  let member = {
    pk: `org#${customer.organization}`,
    sk: `loyaltymember#${customer.id}`,
    gs3pk: `loyaltymember#${customer.id}`,
    gs3sk: `loyaltymember#${customer.createdAt}`,
    id: customer.id,
    firstName: customer.firstName,
    lastName: customer.lastName,
    email: customer.email,
    preferredAddress: customer.preferredAddress,
    enrolledThrough: customer.loyaltyEnrolmentSource,
    status: 'ACTIVE',
    createdAt: customer.createdAt,
    updatedAt: customer.createdAt,
    enrolledAt: customer.enrolledAt,
    enrolled: customer.loyaltyMember ?? false,
    isDeleted: customer.isDeleted,
    searchable: getSearchableString(customer),
    code: generateUniqueCode(),
    dob: null,
    ...(customer.email && {
      gs1pk: `email#${customer.email}`,
      gs1sk: `loyaltymember#${customer.id}`,
    }),
    ...(customer.phoneNumber && {
      gs2pk: `phoneno#${customer.phone.replace(/\s/g, '')}`,
      gs2sk: `loyaltymember#${customer.id}`,
      phone: `${COUNTRY_CODE} ${customer.phoneNumber}`,
    }),
  };

  return member;
};

export const mapLoyaltyMemberBalance = (customer: CustomerModel) => {
  const balance = {
    pk: `loyaltymember#${customer.id}`,
    sk: `balance#${customer.id}`,
    memberId: customer.id,
    availableBalance: customer.loyaltyPointsBalance || 0,
    lifeTimeBalance: customer.lifetimeLoyaltyPoints || 0,
  };
  return balance;
};
