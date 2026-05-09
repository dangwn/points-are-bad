export const normalizePhoneNumber = (countryCode: string, localPhone: string): string => {
  const countryDigits = countryCode.replace(/\D/g, '');
  const localDigits = localPhone.replace(/\D/g, '').replace(/^0+/, '');
  return `${countryDigits}${localDigits}`;
};

export const isCanonicalPhoneNumber = (phoneNumber: string): boolean => {
  return /^\d{1,32}$/.test(phoneNumber);
};
