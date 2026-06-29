import React, { useEffect, useState } from 'react';
import { useMutation } from 'react-query';
import { useRouter } from 'next/router';

import { updateUserPredictions } from '@/lib/requests';
import { preventNonIntegerInput } from '@/lib/change';
import { toLocalDateFromUTC, toLocalTimeFromUTC } from '@/lib/change';
import { isPredictionComplete, splitPredictionsByImminence } from './predictionDisplay';
import styles from '@/styles/PredictionsPage.module.css';
import type { UserPrediction, NewPrediction } from '@/types/predictions';

interface PredictionTableProps {
  predictions: UserPrediction[];
}

const VISIBLE_PREDICTIONS_STEP = 7;

const PredictionsTable: React.FC<PredictionTableProps> = ({ predictions }) => {
  const [predictionsData, setPredictionsData] = useState<UserPrediction[]>(predictions);
  const [predictionError, setPredictionError] = useState<string>('');
  const [visibleCount, setVisibleCount] = useState<number>(VISIBLE_PREDICTIONS_STEP);
  const router = useRouter();

  useEffect(() => {
    setPredictionsData(predictions);
    setPredictionError('');
    setVisibleCount(VISIBLE_PREDICTIONS_STEP);
  }, [predictions]);

  const submitEditedPredictions = useMutation(async () => {
    const newUserPredictions: NewPrediction[] = predictionsData
      .map((pred) => ({
        prediction_id: pred.prediction_id,
        home_goals: pred.home_goals,
        away_goals: pred.away_goals,
        penalties: pred.match.can_have_penalties ? (pred.penalties ?? false) : null,
      }))
      .filter(
        (pred) =>
          pred.home_goals !== null &&
          !isNaN(pred.home_goals) &&
          pred.away_goals !== null &&
          !isNaN(pred.away_goals)
      );

    if (newUserPredictions.length === 0) {
      router.reload();
    }

    try {
      await updateUserPredictions(newUserPredictions);
      router.reload();
    } catch {
      setPredictionError('Something went wrong when updating your predictions. Please try again.');
    }
  });

  const handlePredictionsChange = (predictionId: string, goals: number | null, isHome: boolean) => {
    const newPredictions: UserPrediction[] = [...predictionsData];
    const predictionIndex: number = newPredictions.findIndex(
      (pred) => pred.prediction_id === predictionId
    );
    if (isHome) {
      newPredictions[predictionIndex].home_goals = goals;
    } else {
      newPredictions[predictionIndex].away_goals = goals;
    }
    setPredictionsData(newPredictions);
  };

  const handlePenaltiesChange = (predictionId: string, penalties: boolean) => {
    const newPredictions: UserPrediction[] = [...predictionsData];
    const predictionIndex: number = newPredictions.findIndex(
      (pred) => pred.prediction_id === predictionId
    );
    newPredictions[predictionIndex].penalties = penalties;
    setPredictionsData(newPredictions);
  };

  return (
    <div className={styles.container}>
      <div className={styles.cardList}>
        {(() => {
          const { imminent, later } = splitPredictionsByImminence(predictionsData, new Date());
          const visibleImminent = imminent;
          const visibleLater = later.slice(0, visibleCount);
          const hasMorePredictions = visibleCount < later.length;

          const renderPredictionCard = (prediction: UserPrediction) => (
            <div
              key={prediction.prediction_id}
              className={`${styles.predictionCard} ${
                !isPredictionComplete(prediction) ? styles.incompletePredictionCard : ''
              }`}
            >
              <div className={styles.cardTeams}>
                <span className={styles.teamName}>{prediction.match.home}</span>
                <span className={styles.teamName}>{prediction.match.away}</span>
              </div>
              <div className={styles.cardDateTime}>
                <span className={styles.dateText}>
                  {toLocalDateFromUTC(prediction.match.match_datetime_utc)}
                </span>
                <span className={styles.timeText}>
                  {toLocalTimeFromUTC(prediction.match.match_datetime_utc)}
                </span>
              </div>
              <div className={styles.cardInputs}>
                <input
                  className={styles.goalInput}
                  type="number"
                  onKeyDown={preventNonIntegerInput}
                  min={0}
                  placeholder={
                    prediction.home_goals !== null && !isNaN(prediction.home_goals)
                      ? prediction.home_goals.toString()
                      : '-'
                  }
                  onChange={(e: React.ChangeEvent<HTMLInputElement>) => {
                    handlePredictionsChange(
                      prediction.prediction_id,
                      parseInt(e.target.value, 10),
                      true
                    );
                  }}
                />
                <input
                  className={styles.goalInput}
                  type="number"
                  onKeyDown={preventNonIntegerInput}
                  min={0}
                  placeholder={
                    prediction.away_goals !== null && !isNaN(prediction.away_goals)
                      ? prediction.away_goals.toString()
                      : '-'
                  }
                  onChange={(e: React.ChangeEvent<HTMLInputElement>) => {
                    handlePredictionsChange(
                      prediction.prediction_id,
                      parseInt(e.target.value, 10),
                      false
                    );
                  }}
                />
              </div>
              {prediction.match.can_have_penalties && (
                <div className={styles.cardPenalty}>
                  <span className={styles.penaltyLabel}>Pens</span>
                  <input
                    className={styles.penaltyCheckbox}
                    type="checkbox"
                    checked={prediction.penalties ?? false}
                    onChange={(e) =>
                      handlePenaltiesChange(prediction.prediction_id, e.target.checked)
                    }
                  />
                </div>
              )}
            </div>
          );

          return (
            <>
              {imminent.length > 0 && (
                <section className={styles.predictionGroupSection}>
                  <div className={styles.predictionGroupHeading}>Starting in next 24 hours</div>
                  <div className={styles.groupCardList}>{visibleImminent.map(renderPredictionCard)}</div>
                </section>
              )}
              {visibleLater.length > 0 && (
                <section className={styles.predictionGroupSection}>
                  <div className={styles.predictionGroupHeading}>Later matches</div>
                  <div className={styles.groupCardList}>{visibleLater.map(renderPredictionCard)}</div>
                </section>
              )}
              {hasMorePredictions && (
                <button
                  type="button"
                  className={styles.loadMoreButton}
                  onClick={() => setVisibleCount((prev) => prev + VISIBLE_PREDICTIONS_STEP)}
                >
                  Load more
                </button>
              )}
            </>
          );
        })()}
      </div>
      <button
        className={styles.saveButton}
        onClick={() => {
          submitEditedPredictions.mutate();
        }}
      >
        Save Predictions
      </button>
      {predictionError !== '' && <div className={styles.predictionError}>{predictionError}</div>}
    </div>
  );
};

export default PredictionsTable;
