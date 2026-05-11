import React, { useEffect, useMemo, useState } from 'react';
import { useQuery } from 'react-query';

import Header from '../shared/Header';
import PredictionsTable from './PredictionsTable';
import ResultsTable from './ResultsTable';
import Loading from '../shared/Loading';
import Error from '../shared/Error';
import withUser from '../auth/withUser';

import { QUERY_OPTIONS } from '@/lib/constants';
import { isPredictionEditableUTC } from '@/lib/predictionWindow';
import { getMatchDaySelection, getPredictionConfig, getUserPredictions } from '@/lib/requests';
import styles from '@/styles/PredictionsPage.module.css';
import type { PredictionCutoffConfig } from '@/types/config';
import type { MatchDaySelection } from '@/types/match';
import type { UserPrediction } from '@/types/predictions';

interface PredictionsPageProps {
  username: string,
  isAdmin: boolean
}

const PredictionsPage: React.FC<PredictionsPageProps> = ({username, isAdmin}) => {
  const [selectedMatchDay, setSelectedMatchDay] = useState<number|null>(null);

  const { data, isLoading, isError } = useQuery<UserPrediction[]>(
    'userPredictions',
    getUserPredictions,
    QUERY_OPTIONS
  );

  const {
    data: matchDaySelection,
    isLoading: isMatchDaySelectionLoading,
    isError: isMatchDaySelectionError
  } = useQuery<MatchDaySelection>(
    'predictionsMatchDaySelection',
    getMatchDaySelection,
    QUERY_OPTIONS
  );

  const {
    data: predictionConfig,
    isLoading: isPredictionConfigLoading,
    isError: isPredictionConfigError
  } = useQuery<PredictionCutoffConfig>(
    'predictionConfig',
    getPredictionConfig,
    QUERY_OPTIONS
  );

  useEffect(() => {
    if (selectedMatchDay === null && matchDaySelection) {
      setSelectedMatchDay(matchDaySelection.selected_match_day);
    }
  }, [matchDaySelection, selectedMatchDay]);

  const availableMatchDays: number[] = useMemo(() => {
    const all = [
      matchDaySelection?.current_match_day ?? null,
      matchDaySelection?.next_match_day ?? null,
      selectedMatchDay
    ].filter((v): v is number => v !== null);
    return Array.from(new Set(all)).sort((a, b) => a - b);
  }, [matchDaySelection?.current_match_day, matchDaySelection?.next_match_day, selectedMatchDay]);

  if (isLoading || isMatchDaySelectionLoading || isPredictionConfigLoading) {
    return <Loading />;
  };

  if (isError || isMatchDaySelectionError || isPredictionConfigError) {
    return <Error />
  };

  const cutoffTimeUTC: string = predictionConfig?.prediction_cutoff_time_utc || '00:00';
  const nowUTC: Date = new Date();

  const upcomingPredictions: UserPrediction[] = data?.filter(
    (pred) => isPredictionEditableUTC(pred.match, cutoffTimeUTC, nowUTC)
  ).filter(
    (pred) => (selectedMatchDay !== null && pred.match.match_day === selectedMatchDay)
  ) || [];
  const previousPredictions: UserPrediction[] = data?.filter(
    (pred) => !isPredictionEditableUTC(pred.match, cutoffTimeUTC, nowUTC)
  ) || [];

  return (
    <div>
      <Header
        isAdmin={isAdmin}
      />
      {upcomingPredictions.length > 0 && (
        <PredictionsTable
          predictions={upcomingPredictions}
          filterControl={(
            <div className={styles.matchDayFilterRow}>
              <select
                id='predictionsMatchDayFilter'
                className={styles.matchDayFilterSelect}
                value={selectedMatchDay ?? ''}
                disabled={availableMatchDays.length === 0}
                onChange={(e) => {
                  const nextValue = e.target.value;
                  setSelectedMatchDay(nextValue === '' ? null : Number(nextValue));
                }}
              >
                {availableMatchDays.length === 0 && (
                  <option value=''>No matchdays found</option>
                )}
                {availableMatchDays.map((matchDay) => (
                  <option key={matchDay} value={matchDay}>Match Day {matchDay}</option>
                ))}
              </select>
            </div>
          )}
        />
      )}
      {selectedMatchDay !== null && upcomingPredictions.length === 0 && (
        <div className={styles.emptyPredictions}>No upcoming predictions for match day {selectedMatchDay}.</div>
      )}
      <ResultsTable predictions={previousPredictions.toReversed()} />
    </div>
  )
};

export default withUser(PredictionsPage);
