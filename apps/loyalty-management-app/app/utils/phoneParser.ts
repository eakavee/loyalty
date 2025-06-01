import { COUNTRIES, DEFAULT_COUNTRY } from '@oolio-group/design-common';

export const parsePhoneString = (phoneString: string) => {
  if (phoneString === undefined || phoneString === null || phoneString === '') {
    return {
      country: DEFAULT_COUNTRY,
      phoneNumber: '',
    };
  }
  let phoneValue = {
    country: DEFAULT_COUNTRY,
    phoneNumber: '',
  };

  if (phoneString && typeof phoneString === 'string') {
    const spaceIndex = phoneString.indexOf(' ');

    if (spaceIndex > 0) {
      const callingCode = phoneString.substring(0, spaceIndex);
      const country =
        COUNTRIES.find(c => c.callingCode === callingCode) || DEFAULT_COUNTRY;
      const phoneNumber = phoneString.substring(spaceIndex + 1);
      phoneValue = { country, phoneNumber };
    } else {
      const country = COUNTRIES.find(c => c.callingCode === phoneString);
      if (country) {
        phoneValue = { country, phoneNumber: '' };
      } else {
        phoneValue = { country: DEFAULT_COUNTRY, phoneNumber: phoneString };
      }
    }
  }

  return phoneValue;
};
