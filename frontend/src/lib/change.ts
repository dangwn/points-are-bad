export const preventNegativeInputs = (e: React.KeyboardEvent<HTMLInputElement>): void => {
  if (e.key === '-' || e.key === '_') {
    e.preventDefault();
  }
};

const parseUTCTime = (timeString: string): { hours: number; minutes: number } => {
  const parts = timeString.split(':');
  if (parts.length < 2) {
    throw new Error('Invalid UTC time string');
  }

  const hours = Number(parts[0]);
  const minutes = Number(parts[1]);

  if (
    !Number.isInteger(hours) ||
    !Number.isInteger(minutes) ||
    hours < 0 ||
    hours > 23 ||
    minutes < 0 ||
    minutes > 59
  ) {
    throw new Error('Invalid UTC time value');
  }

  return { hours, minutes };
};

const parseDateParts = (dateString: string): { year: number; month: number; day: number } => {
  const parts = dateString.split('-');
  if (parts.length < 3) {
    throw new Error('Invalid date string');
  }

  const year = Number(parts[0]);
  const month = Number(parts[1]);
  const day = Number(parts[2]);

  if (!Number.isInteger(year) || !Number.isInteger(month) || !Number.isInteger(day)) {
    throw new Error('Invalid date value');
  }

  return { year, month, day };
};

const createLocalDateFromUTCDateTime = (dateString: string, timeString: string): Date => {
  const { year, month, day } = parseDateParts(dateString);
  const { hours, minutes } = parseUTCTime(timeString);
  return new Date(Date.UTC(year, month - 1, day, hours, minutes, 0, 0));
};

const formatTimeHHMM = (date: Date): string => {
  const hours = String(date.getHours()).padStart(2, '0');
  const minutes = String(date.getMinutes()).padStart(2, '0');
  return `${hours}:${minutes}`;
};

export const toLocalTimeFromUTC = (dateString: string, timeString: string): string => {
  try {
    const localDate = createLocalDateFromUTCDateTime(dateString, timeString);
    return localDate.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' });
  } catch {
    return timeString;
  }
};

export const toLocalDateFromUTC = (dateString: string, timeString: string): string => {
  try {
    const localDate = createLocalDateFromUTCDateTime(dateString, timeString);
    const day = String(localDate.getDate()).padStart(2, '0');
    const month = String(localDate.getMonth() + 1).padStart(2, '0');
    return `${day}/${month}`;
  } catch {
    return formatDate(dateString);
  }
};

export const toLocalTimeOfDayFromUTC = (
  utcTimeString: string,
  referenceDate: Date = new Date()
): string => {
  try {
    const { hours, minutes } = parseUTCTime(utcTimeString);
    const utcDate = new Date(
      Date.UTC(
        referenceDate.getUTCFullYear(),
        referenceDate.getUTCMonth(),
        referenceDate.getUTCDate(),
        hours,
        minutes,
        0,
        0
      )
    );
    return utcDate.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' });
  } catch {
    return utcTimeString;
  }
};

export const toLocalTimeInputFromUTC = (
  utcTimeString: string,
  referenceDate: Date = new Date()
): string => {
  try {
    const { hours, minutes } = parseUTCTime(utcTimeString);
    const utcDate = new Date(
      Date.UTC(
        referenceDate.getUTCFullYear(),
        referenceDate.getUTCMonth(),
        referenceDate.getUTCDate(),
        hours,
        minutes,
        0,
        0
      )
    );
    return formatTimeHHMM(utcDate);
  } catch {
    return utcTimeString;
  }
};

export const toUTCTimeFromLocalInput = (
  localTimeString: string,
  referenceDate: Date = new Date()
): string => {
  try {
    const { hours, minutes } = parseUTCTime(localTimeString);
    const localDate = new Date(
      referenceDate.getFullYear(),
      referenceDate.getMonth(),
      referenceDate.getDate(),
      hours,
      minutes,
      0,
      0
    );

    const utcHours = String(localDate.getUTCHours()).padStart(2, '0');
    const utcMinutes = String(localDate.getUTCMinutes()).padStart(2, '0');
    return `${utcHours}:${utcMinutes}`;
  } catch {
    return localTimeString;
  }
};

export const createPositionString = (position: number | string | null): string => {
  if (position === null) {
    return '-';
  }

  const suffixes = ['th', 'st', 'nd', 'rd'];
  const positionNumber = parseInt(position.toString(), 10);
  const suffix =
    positionNumber % 100 >= 11 && positionNumber % 100 <= 13
      ? suffixes[0]
      : suffixes[positionNumber % 10 <= 3 ? positionNumber % 10 : 0];
  return `${position}${suffix}`;
};

export const formatDate = (dateString: string): string => {
  const parts = dateString.split('-');
  return `${parts[2]}/${parts[1]}`;
};

export const formatUTCTime = (timeString: string): string => {
  const parts = timeString.split(':');
  if (parts.length < 2) {
    return timeString;
  }
  return `${parts[0]}:${parts[1]} UTC`;
};
