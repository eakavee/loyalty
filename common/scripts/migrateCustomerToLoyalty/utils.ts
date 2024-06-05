import { CustomerModel } from '@oolio-group/dal';

const getSearchableString = (customer: CustomerModel) => {
  const firstName = customer.firstName.toLowerCase();
  const lastName = customer.lastName.toLowerCase();
  const email = customer.email.toLowerCase();
  const phoneNumber = customer.phoneNumber.toLowerCase();

  return `${firstName}${lastName} ${lastName}${firstName} ${email} ${phoneNumber}`;
};

export const mapCustomerToLoyaltyMember = (customer: CustomerModel) => {
  const member = {
    pk: `org#${customer.organization}`,
    sk: `loyaltymember#${customer.id}`,
    gs3pk: `loyaltymember#${customer.id}`,
    gs3sk: `loyaltymember#${customer.createdAt}`,
    id: customer.id,
    firstName: customer.firstName,
    lastName: customer.lastName,
    email: customer.email,
    phone: customer.phoneNumber,
    preferredAddress: customer.preferredAddress,
    enrolledThrough: customer.loyaltyEnrolmentSource,
    status: customer.loyaltyMember ? 'ACTIVE' : 'INACTIVE',
    createdAt: customer.createdAt,
    enrolledAt: customer.enrolledAt,
    enrolled: customer.loyaltyMember ?? false,
    isDeleted: customer.isDeleted,
    searchable: getSearchableString(customer),
  };

  if (customer.email) {
    member['gs1pk'] = `email#${customer.email}`;
    member['gs1sk'] = `loyaltymember#${customer.id}`;
  }

  if (customer.phoneNumber) {
    member['gs2pk'] = `phoneno#${customer.phoneNumber}`;
    member['gs2sk'] = `loyaltymember#${customer.id}`;
  }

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
