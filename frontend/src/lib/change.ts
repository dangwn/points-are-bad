export const preventNonIntegerInput = (e: React.KeyboardEvent<HTMLInputElement>): void => {
  const allowed = ['Backspace', 'Delete', 'Tab', 'ArrowLeft', 'ArrowRight', 'Home', 'End'];
  if (allowed.includes(e.key) || e.ctrlKey || e.metaKey) {
    return;
  }
  if (!/^[0-9]$/.test(e.key)) {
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

const parseUTCDateTime = (utcDateTimeString: string): Date => {
  const date = new Date(utcDateTimeString);
  if (Number.isNaN(date.getTime())) {
    throw new Error('Invalid UTC datetime string');
  }
  return date;
};

const formatTimeHHMM = (date: Date): string => {
  const hours = String(date.getHours()).padStart(2, '0');
  const minutes = String(date.getMinutes()).padStart(2, '0');
  return `${hours}:${minutes}`;
};

export const toLocalTimeFromUTC = (utcDateTimeString: string): string => {
  try {
    const localDate = parseUTCDateTime(utcDateTimeString);
    return localDate.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' });
  } catch {
    return utcDateTimeString;
  }
};

export const toLocalDateFromUTC = (utcDateTimeString: string): string => {
  try {
    const localDate = parseUTCDateTime(utcDateTimeString);
    const day = String(localDate.getDate()).padStart(2, '0');
    const month = String(localDate.getMonth() + 1).padStart(2, '0');
    return `${day}/${month}`;
  } catch {
    return formatDate(utcDateTimeString.slice(0, 10));
  }
};

export const toLocalDateTimeInputFromUTC = (utcDateTimeString: string): string => {
  try {
    const localDate = parseUTCDateTime(utcDateTimeString);
    const year = localDate.getFullYear();
    const month = String(localDate.getMonth() + 1).padStart(2, '0');
    const day = String(localDate.getDate()).padStart(2, '0');
    const hours = String(localDate.getHours()).padStart(2, '0');
    const minutes = String(localDate.getMinutes()).padStart(2, '0');
    return `${year}-${month}-${day}T${hours}:${minutes}`;
  } catch {
    return '';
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

export const toUTCDateTimeFromLocalInput = (localDateTimeString: string): string => {
  const localDate = new Date(localDateTimeString);
  if (Number.isNaN(localDate.getTime())) {
    throw new Error('Invalid local datetime value');
  }
  return localDate.toISOString();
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
  if (parts.length < 3) {
    return dateString;
  }
  return `${parts[2]}/${parts[1]}`;
};

export const formatUTCTime = (timeString: string): string => {
  const parts = timeString.split(':');
  if (parts.length < 2) {
    return timeString;
  }
  return `${parts[0]}:${parts[1]} UTC`;
};
