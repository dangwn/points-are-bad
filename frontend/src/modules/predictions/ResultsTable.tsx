import React from 'react';
import { useQuery } from 'react-query';

import { NULL_PREDICTION_PENALTY } from '@/lib/constants';
import { getPredictionMatrix } from '@/lib/requests';
import styles from '@/styles/PredictionsPage.module.css';
import type { UserPrediction } from '@/types/predictions';

import PredictionScoreMatrixModal from './PredictionScoreMatrixModal';

interface ResultsTableResults {
  predictions: UserPrediction[];
}

const VISIBLE_RESULTS_STEP = 7;

const calculateMatchPoints = (pred: UserPrediction): number => {
  if (pred.home_goals === null || pred.away_goals === null) {
    return NULL_PREDICTION_PENALTY;
  }
  if (pred.match.home_goals === null || pred.match.away_goals === null) {
    return 0;
  }

  let points =
    Math.abs(pred.home_goals - pred.match.home_goals) +
    Math.abs(pred.away_goals - pred.match.away_goals);

  if (
    pred.match.can_have_penalties &&
    pred.match.penalties !== null &&
    (pred.penalties ?? false) !== pred.match.penalties
  ) {
    points += 1;
  }

  return points;
};

const displayScore = (goals: number | null): string | number => {
  if (goals === null) {
    return '-';
  }
  return goals;
};

const ResultsTable: React.FC<ResultsTableResults> = ({ predictions }) => {
  const [visibleCount, setVisibleCount] = React.useState<number>(VISIBLE_RESULTS_STEP);
  const [selectedMatchId, setSelectedMatchId] = React.useState<string | null>(null);

  const {
    data: matrix,
    isLoading: isMatrixLoading,
    isError: isMatrixError,
  } = useQuery(
    ['predictionMatrix', selectedMatchId],
    async () => {
      if (selectedMatchId === null) {
        throw new Error('Selected match id is missing');
      }
      return getPredictionMatrix(selectedMatchId);
    },
    {
      enabled: selectedMatchId !== null,
      refetchOnWindowFocus: false,
      retry: 1,
    }
  );

  React.useEffect(() => {
    setVisibleCount(VISIBLE_RESULTS_STEP);
  }, [predictions]);

  if (predictions.length === 0) {
    return null;
  }

  const visiblePredictions = predictions.slice(0, visibleCount);
  const hasMoreResults = visibleCount < predictions.length;
  const selectedPrediction = selectedMatchId
    ? predictions.find((prediction) => prediction.match.match_id === selectedMatchId) ?? null
    : null;

  return (
    <div className={styles.container}>
      <div className={styles.resultsSection}>
        <div className={styles.resultsHeader}>
          <span className={styles.resultsHeaderMatch}>MATCH</span>
          <span className={styles.resultsHeaderPred}>PRED</span>
          <span className={styles.resultsHeaderActual}>ACTUAL</span>
          <span className={styles.resultsHeaderPens}>PENS</span>
          <span className={styles.resultsHeaderPts}>PTS</span>
        </div>
        <div className={styles.resultsList}>
          {visiblePredictions.map((prediction, index) => {
            const points = calculateMatchPoints(prediction);
            const penaltyCorrect =
              prediction.match.can_have_penalties &&
              prediction.match.penalties !== null &&
              (prediction.penalties ?? false) === prediction.match.penalties;

            return (
              <button
                key={prediction.prediction_id || index}
                type="button"
                className={styles.resultCardButton}
                onClick={() => setSelectedMatchId(prediction.match.match_id)}
              >
                <div className={styles.resultCard}>
                <div className={styles.resultMatch}>
                  <span className={styles.resultHome}>{prediction.match.home}</span>
                  <span className={styles.resultAway}>{prediction.match.away}</span>
                </div>
                <div className={styles.resultPred}>
                  <span>{displayScore(prediction.home_goals)}</span>
                  <span>{displayScore(prediction.away_goals)}</span>
                </div>
                <div className={styles.resultActual}>
                  <span>{displayScore(prediction.match.home_goals)}</span>
                  <span>{displayScore(prediction.match.away_goals)}</span>
                </div>
                <div className={styles.resultPens}>
                  {prediction.match.can_have_penalties && prediction.match.penalties !== null ? (
                    <span
                      className={penaltyCorrect ? styles.resultPensCorrect : styles.resultPensWrong}
                    >
                      {penaltyCorrect ? '+0' : '+1'}
                    </span>
                  ) : (
                    <span>-</span>
                  )}
                </div>
                <div
                  className={`${styles.resultPts} ${
                    points === 0 ? styles.resultPtsZero : styles.resultPtsPositive
                  }`}
                >
                  {points}
                </div>
                </div>
              </button>
            );
          })}
        </div>
        {hasMoreResults && (
          <button
            type="button"
            className={styles.loadMoreButton}
            onClick={() => setVisibleCount((prev) => prev + VISIBLE_RESULTS_STEP)}
          >
            Load more
          </button>
        )}
      </div>
      <PredictionScoreMatrixModal
        isOpen={selectedMatchId !== null}
        onClose={() => setSelectedMatchId(null)}
        matrix={matrix ?? null}
        isLoading={isMatrixLoading}
        isError={isMatrixError}
        userHomeGoals={selectedPrediction?.home_goals ?? null}
        userAwayGoals={selectedPrediction?.away_goals ?? null}
      />
    </div>
  );
};

export default ResultsTable;
