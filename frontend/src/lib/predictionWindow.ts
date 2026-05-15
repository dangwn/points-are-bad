type MatchDateTime = {
  match_datetime_utc: string;
};

const getPredictionLockTimeUTC = (match: MatchDateTime, cutoffHoursBefore: number): Date => {
  const matchStartUTC = new Date(match.match_datetime_utc);
  if (Number.isNaN(matchStartUTC.getTime())) {
    throw new Error('Invalid UTC datetime value');
  }
  return new Date(matchStartUTC.getTime() - cutoffHoursBefore * 60 * 60 * 1000);
};

export const isPredictionEditableUTC = (
  match: MatchDateTime,
  cutoffHoursBefore: number,
  nowUTC: Date = new Date()
): boolean => {
  const lockTime = getPredictionLockTimeUTC(match, cutoffHoursBefore);
  return nowUTC.getTime() < lockTime.getTime();
};
