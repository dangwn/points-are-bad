type MatchDateTime = {
  match_date: string;
  match_time_utc: string;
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

const combineUTCDateTime = (dateString: string, timeString: string): Date => {
  const [yearString, monthString, dayString] = dateString.split('-');
  const year = Number(yearString);
  const month = Number(monthString);
  const day = Number(dayString);

  if (!Number.isInteger(year) || !Number.isInteger(month) || !Number.isInteger(day)) {
    throw new Error('Invalid match date value');
  }

  const { hour, minute } = parseTimeToHourMinute(timeString);
  return new Date(Date.UTC(year, month - 1, day, hour, minute, 0, 0));
};

const getPredictionLockTimeUTC = (match: MatchDateTime, predictionCutoffTimeUTC: string): Date => {
  const matchStartTimeUTC = combineUTCDateTime(match.match_date, match.match_time_utc);
  const dayCutoffTimeUTC = combineUTCDateTime(match.match_date, predictionCutoffTimeUTC);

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
