type MatchDateTime = {
  match_datetime_utc: string;
};

const parseTimeToHourMinute = (value: string): { hour: number; minute: number } => {
  const [hourString, minuteString] = value.split(':');
  const hour = Number(hourString);
  const minute = Number(minuteString);

  if (
    !Number.isInteger(hour) ||
    !Number.isInteger(minute) ||
    hour < 0 ||
    hour > 23 ||
    minute < 0 ||
    minute > 59
  ) {
    throw new Error('Invalid HH:MM UTC time value');
  }

  return { hour, minute };
};

const parseUTCDateTime = (value: string): Date => {
  const parsed = new Date(value);
  if (Number.isNaN(parsed.getTime())) {
    throw new Error('Invalid UTC datetime value');
  }
  return parsed;
};

const getPredictionLockTimeUTC = (match: MatchDateTime, predictionCutoffTimeUTC: string): Date => {
  const matchStartTimeUTC = parseUTCDateTime(match.match_datetime_utc);
  const { hour, minute } = parseTimeToHourMinute(predictionCutoffTimeUTC);
  const dayCutoffTimeUTC = new Date(
    Date.UTC(
      matchStartTimeUTC.getUTCFullYear(),
      matchStartTimeUTC.getUTCMonth(),
      matchStartTimeUTC.getUTCDate(),
      hour,
      minute,
      0,
      0
    )
  );

  return dayCutoffTimeUTC.getTime() < matchStartTimeUTC.getTime()
    ? dayCutoffTimeUTC
    : matchStartTimeUTC;
};

export const isPredictionEditableUTC = (
  match: MatchDateTime,
  predictionCutoffTimeUTC: string,
  nowUTC: Date = new Date()
): boolean => {
  const predictionLockTimeUTC = getPredictionLockTimeUTC(match, predictionCutoffTimeUTC);
  return nowUTC.getTime() < predictionLockTimeUTC.getTime();
};
