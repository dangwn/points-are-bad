import React, { useEffect, useMemo, useState } from 'react';
import { useQuery } from 'react-query';

import Header from '../shared/Header';
import PredictionsTable from './PredictionsTable';
import ResultsTable from './ResultsTable';
import Loading from '../shared/Loading';
import Error from '../shared/Error';
import withUser from '../auth/withUser';

import { QUERY_OPTIONS } from '@/lib/constants';
import { getAllMatchDays, getPredictionsByMatchDay } from '@/lib/requests';
import styles from '@/styles/PredictionsPage.module.css';
import type { AllMatchDays } from '@/types/match';
import type { UserPrediction, UserPredictionsByMatchDay } from '@/types/predictions';

interface PredictionsPageProps {
  username: string;
  isAdmin: boolean;
}

const PredictionsPage: React.FC<PredictionsPageProps> = ({ username, isAdmin }) => {
  const [selectedMatchDay, setSelectedMatchDay] = useState<number | null>(null);
  const [activeTab, setActiveTab] = useState<'predictions' | 'results'>('predictions');
  const [predictionsByDay, setPredictionsByDay] = useState<
    Record<number, UserPredictionsByMatchDay>
  >({});
  const [isPredictionsByDayLoading, setIsPredictionsByDayLoading] = useState<boolean>(false);
  const [isPredictionsByDayError, setIsPredictionsByDayError] = useState<boolean>(false);

  const {
    data: allMatchDays,
    isLoading: isAllMatchDaysLoading,
    isError: isAllMatchDaysError,
  } = useQuery<AllMatchDays>('predictionsAllMatchDays', getAllMatchDays, QUERY_OPTIONS);

  useEffect(() => {
    if (!allMatchDays) {
      return;
    }

    const availableMatchDays = [
      ...allMatchDays.upcoming_matchdays,
      ...allMatchDays.complete_matchdays,
    ].filter((value, index, self) => self.indexOf(value) === index);

    if (availableMatchDays.length === 0) {
      if (selectedMatchDay !== null) {
        setSelectedMatchDay(null);
      }
      return;
    }

    if (selectedMatchDay === null || !availableMatchDays.includes(selectedMatchDay)) {
      if (allMatchDays.upcoming_matchdays.length > 0) {
        setSelectedMatchDay(allMatchDays.upcoming_matchdays[0]);
      } else {
        setSelectedMatchDay(availableMatchDays[0]);
      }
    }
  }, [allMatchDays, selectedMatchDay]);

  useEffect(() => {
    let cancelled = false;

    const fetchPredictions = async () => {
      if (selectedMatchDay === null || predictionsByDay[selectedMatchDay]) {
        return;
      }

      setIsPredictionsByDayLoading(true);
      setIsPredictionsByDayError(false);
      try {
        const payload = await getPredictionsByMatchDay(selectedMatchDay);
        if (!cancelled) {
          setPredictionsByDay((prev) => ({
            ...prev,
            [selectedMatchDay]: payload,
          }));
        }
      } catch {
        if (!cancelled) {
          setIsPredictionsByDayError(true);
        }
      } finally {
        if (!cancelled) {
          setIsPredictionsByDayLoading(false);
        }
      }
    };

    fetchPredictions();

    return () => {
      cancelled = true;
    };
  }, [selectedMatchDay, predictionsByDay]);

  const availableMatchDays: number[] = useMemo(() => {
    if (!allMatchDays) {
      return [];
    }

    const values = [...allMatchDays.complete_matchdays, ...allMatchDays.upcoming_matchdays];
    return Array.from(new Set(values)).sort((a, b) => a - b);
  }, [allMatchDays]);

  if (isAllMatchDaysLoading || isPredictionsByDayLoading) {
    return <Loading />;
  }

  if (isAllMatchDaysError || isPredictionsByDayError) {
    return <Error />;
  }

  const selectedPredictions: UserPredictionsByMatchDay | null =
    selectedMatchDay === null ? null : predictionsByDay[selectedMatchDay] || null;

  const upcomingPredictions: UserPrediction[] = selectedPredictions?.upcoming_predictions || [];
  const previousPredictions: UserPrediction[] = selectedPredictions?.completed_predictions || [];
  const hasNoMatchDays = availableMatchDays.length === 0;
  const showEmptyUpcomingState =
    hasNoMatchDays || (selectedMatchDay !== null && upcomingPredictions.length === 0);
  const showEmptyResultsState =
    hasNoMatchDays || (selectedMatchDay !== null && previousPredictions.length === 0);

  const matchDayFilterControl = (
    <div className={styles.matchDayFilterRow}>
      <select
        id="predictionsMatchDayFilter"
        className={styles.matchDayFilterSelect}
        value={selectedMatchDay ?? ''}
        disabled={availableMatchDays.length === 0}
        onChange={(e) => {
          const nextValue = e.target.value;
          setSelectedMatchDay(nextValue === '' ? null : Number(nextValue));
        }}
      >
        {availableMatchDays.length === 0 && <option value="">No matchdays found</option>}
        {availableMatchDays.map((matchDay) => (
          <option key={matchDay} value={matchDay}>
            Match Day {matchDay}
          </option>
        ))}
      </select>
    </div>
  );

  const pageControls = (
    <div className={styles.container}>
      <div className={styles.pageTitle}>Predictions</div>
      {matchDayFilterControl}
      <div className={styles.tabBar} role="tablist" aria-label="Predictions and results tabs">
        <button
          type="button"
          role="tab"
          aria-selected={activeTab === 'predictions'}
          className={`${styles.tabButton} ${
            activeTab === 'predictions' ? styles.tabButtonActive : ''
          }`}
          onClick={() => setActiveTab('predictions')}
        >
          Predictions
        </button>
        <button
          type="button"
          role="tab"
          aria-selected={activeTab === 'results'}
          className={`${styles.tabButton} ${activeTab === 'results' ? styles.tabButtonActive : ''}`}
          onClick={() => setActiveTab('results')}
        >
          Results
        </button>
      </div>
    </div>
  );

  return (
    <div>
      <Header isAdmin={isAdmin} />
      {pageControls}
      {activeTab === 'predictions' && upcomingPredictions.length > 0 && (
        <PredictionsTable predictions={upcomingPredictions} />
      )}
      {activeTab === 'predictions' && showEmptyUpcomingState && (
        <div className={`${styles.container} ${styles.emptyStateContainer}`}>
          <div className={styles.emptyPredictions}>
            {hasNoMatchDays
              ? 'No upcoming matches found.'
              : `No upcoming predictions for match day ${selectedMatchDay}.`}
          </div>
        </div>
      )}
      {activeTab === 'results' && previousPredictions.length > 0 && (
        <ResultsTable
          predictions={previousPredictions
            .slice()
            .sort((a, b) => b.match.match_datetime_utc.localeCompare(a.match.match_datetime_utc))}
        />
      )}
      {activeTab === 'results' && showEmptyResultsState && (
        <div className={`${styles.container} ${styles.emptyStateContainer}`}>
          <div className={styles.emptyPredictions}>
            {hasNoMatchDays
              ? 'No completed matches found.'
              : `No completed predictions for match day ${selectedMatchDay}.`}
          </div>
        </div>
      )}
    </div>
  );
};

export default withUser(PredictionsPage);
