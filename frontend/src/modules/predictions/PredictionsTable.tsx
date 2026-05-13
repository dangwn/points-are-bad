import React, { useEffect, useState } from 'react';
import { useMutation } from 'react-query';
import { useRouter } from 'next/router';

import { updateUserPredictions } from '@/lib/requests';
import { preventNegativeInputs } from '@/lib/change';
import { toLocalDateFromUTC, toLocalTimeFromUTC } from '@/lib/change';
import styles from '@/styles/PredictionsPage.module.css';
import type { UserPrediction, NewPrediction } from '@/types/predictions';

interface PredictionTableProps {
  predictions: UserPrediction[];
  filterControl?: React.ReactNode;
}

const PredictionsTable: React.FC<PredictionTableProps> = ({ predictions, filterControl }) => {
  const [predictionsData, setPredictionsData] = useState<UserPrediction[]>(predictions);
  const [isEditing, setIsEditing] = useState<boolean>(false);
  const [predictionError, setPredictionError] = useState<string>('');
  const router = useRouter();

  useEffect(() => {
    setPredictionsData(predictions);
    setIsEditing(false);
    setPredictionError('');
  }, [predictions]);

  const submitEditedPredictions = useMutation(async () => {
    // Reduce data to new prediction type, and remove nulls and NaNs
    const newUserPredictions: NewPrediction[] = predictionsData
      .map((pred) => ({
        prediction_id: pred.prediction_id,
        home_goals: pred.home_goals,
        away_goals: pred.away_goals,
        penalties: pred.penalties,
      }))
      .filter(
        (pred) =>
          pred.home_goals !== null &&
          !isNaN(pred.home_goals) &&
          pred.away_goals !== null &&
          !isNaN(pred.away_goals)
      );
    // No need to send the request if there are no predictions to send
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
      <div className={styles.tableTitle}>Predictions</div>
      {filterControl}
      <table className={styles.table}>
        <colgroup>
          <col style={{ width: '25%' }} />
          <col style={{ width: '35%' }} />
          <col style={{ width: '25%' }} />
          <col style={{ width: '15%' }} />
        </colgroup>
        <tbody>
          {predictionsData.map((prediction) => (
            <React.Fragment key={prediction.prediction_id}>
              <tr>
                <td className={styles.tableElement} rowSpan={2}>
                  {`${toLocalDateFromUTC(prediction.match.match_datetime_utc)} ${toLocalTimeFromUTC(
                    prediction.match.match_datetime_utc
                  )}`}
                </td>
                <td className={styles.tableElement}>{prediction.match.home}</td>
                {isEditing ? (
                  <td className={styles.tableElement}>
                    <input
                      className={styles.tableInput}
                      type="number"
                      onKeyDown={preventNegativeInputs}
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
                  </td>
                ) : (
                  <td className={styles.tableElement}>
                    {prediction.home_goals !== null ? prediction.home_goals : '-'}
                  </td>
                )}
                <td className={styles.tableElement}>Pens?</td>
              </tr>
              <tr>
                <td className={styles.tableElement}>{prediction.match.away}</td>
                {isEditing ? (
                  <td className={styles.tableElement}>
                    <input
                      className={styles.tableInput}
                      type="number"
                      onKeyDown={preventNegativeInputs}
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
                  </td>
                ) : (
                  <td className={styles.tableElement}>
                    {prediction.away_goals !== null ? prediction.away_goals : '-'}
                  </td>
                )}
                {prediction.match.can_have_penalties ? (
                  isEditing ? (
                    <td className={styles.tableElement}>
                      <input
                        className={styles.penaltyCheckbox}
                        type="checkbox"
                        checked={prediction.penalties ?? false}
                        onChange={(e) =>
                          handlePenaltiesChange(prediction.prediction_id, e.target.checked)
                        }
                      />
                    </td>
                  ) : (
                    <td className={styles.tableElement}>
                      {prediction.penalties === null ? '-' : prediction.penalties ? 'Yes' : 'No'}
                    </td>
                  )
                ) : (
                  <td className={styles.tableElement}>-</td>
                )}
              </tr>
              <tr>
                <td colSpan={4}>
                  <hr className={styles.hr} />
                </td>
              </tr>
            </React.Fragment>
          ))}
          {isEditing ? (
            <tr>
              <td colSpan={4}>
                <button
                  className={styles.button}
                  onClick={() => {
                    submitEditedPredictions.mutate();
                  }}
                >
                  Save
                </button>
              </td>
            </tr>
          ) : null}
          <tr>
            <td colSpan={4}>
              <button
                className={styles.button}
                onClick={() => {
                  setIsEditing(!isEditing);
                  setPredictionError('');
                }}
              >
                {isEditing ? 'Cancel' : 'Edit'}
              </button>
            </td>
          </tr>
        </tbody>
      </table>
      {predictionError === '' ? null : (
        <div className={styles.predictionError}>{predictionError}</div>
      )}
    </div>
  );
};

export default PredictionsTable;
