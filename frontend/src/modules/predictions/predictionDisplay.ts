import type { UserPrediction } from '@/types/predictions';

const MILLISECONDS_IN_HOUR = 60 * 60 * 1000;
const IMMINENCE_WINDOW_HOURS = 24;

type PredictionImminenceGroups = {
  imminent: UserPrediction[];
  later: UserPrediction[];
};

export const isPredictionComplete = (prediction: UserPrediction): boolean =>
  prediction.home_goals !== null &&
  !isNaN(prediction.home_goals) &&
  prediction.away_goals !== null &&
  !isNaN(prediction.away_goals);

export const splitPredictionsByImminence = (
  predictions: UserPrediction[],
  now: Date
): PredictionImminenceGroups => {
  const nowTimestamp = now.getTime();
  const imminentUpperBound = nowTimestamp + IMMINENCE_WINDOW_HOURS * MILLISECONDS_IN_HOUR;
  const groups: PredictionImminenceGroups = { imminent: [], later: [] };

  predictions.forEach((prediction) => {
    const kickoff = new Date(prediction.match.match_datetime_utc).getTime();

    if (kickoff >= nowTimestamp && kickoff <= imminentUpperBound) {
      groups.imminent.push(prediction);
      return;
    }

    if (kickoff > imminentUpperBound) {
      groups.later.push(prediction);
    }
  });

  return groups;
};
