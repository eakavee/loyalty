import { CustomerModel } from '@oolio-group/dal';

type PhoneData = {
  phone?: string;
  phoneNumber?: string;
};

function extractPhoneComponents(data: PhoneData): [string, string] {
  if (!data.phoneNumber || !data.phone) {
    return ['', ''];
  }
  // Remove any non-digit characters from both phone numbers
  const fullPhone = data.phone.replace(/\D/g, '');
  let localPhone = data.phoneNumber.replace(/\D/g, '');

  if (localPhone.startsWith('0')) {
    localPhone = localPhone.slice(1);
  }

  // Check if the full phone number ends with the local phone number
  if (fullPhone.endsWith(localPhone)) {
    // Extract the country code
    const countryCode = fullPhone.slice(
      0,
      fullPhone.length - localPhone.length,
    );

    // Return the country code with a '+' prefix and the local phone number
    return [`+${countryCode}`, localPhone];
  } else {
    return ['', ''];
  }
}

const getSearchableString = (
  customer: CustomerModel,
  code: string,
  countryCode: string,
  phoneNumber: string,
) => {
  const firstName = customer.firstName.toLowerCase();
  const lastName = customer.lastName.toLowerCase();
  const email = customer.email?.toLowerCase();
  const phone =
    countryCode && phoneNumber ? `${countryCode}${phoneNumber}` : '';

  return `${firstName || ''}${lastName || ''} ${lastName || ''}${
    firstName || ''
  } ${email || ''} ${phone || ''} ${code?.toLowerCase() || ''}`.trim();
};

const generateUniqueCode = (): string => {
  const max = 9999999999;

  const code = Math.floor(Math.random() * max);
  return `LY${code.toString().padStart(10, '0')}`;
};

export const mapCustomerToLoyaltyMember = (customer: CustomerModel) => {
  const phoneData: PhoneData = {
    phone: customer.phone,
    phoneNumber: customer.phoneNumber,
  };
  const result = extractPhoneComponents(phoneData);
  const [countryCode, phoneNumber] = result;

  const code = generateUniqueCode();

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
    searchable: getSearchableString(customer, code, countryCode, phoneNumber),
    code: code,
    dob: null,
    ...(customer.email && {
      gs1pk: `email#${customer.email}`,
      gs1sk: `loyaltymember#${customer.id}`,
    }),
    ...(countryCode &&
      phoneNumber && {
        gs2pk: `phoneno#${countryCode}${phoneNumber}`,
        gs2sk: `loyaltymember#${customer.id}`,
        phone: `${countryCode} ${phoneNumber}`,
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
