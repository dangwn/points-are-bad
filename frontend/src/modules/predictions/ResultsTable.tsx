import React, { useEffect, useState } from 'react';

import { NULL_PREDICTION_PENALTY } from '@/lib/constants';
import styles from '@/styles/PredictionsPage.module.css';
import type { UserPrediction } from '@/types/predictions';

interface ResultsTableResults {
  predictions: UserPrediction[];
}

const calculateMatchPoints = (pred: UserPrediction): number => {
  if (pred.match.home_goals === null || pred.match.away_goals === null) {
    return 0;
  } else if (pred.home_goals === null || pred.away_goals === null) {
    return NULL_PREDICTION_PENALTY;
  }
  return (
    Math.abs(pred.home_goals - pred.match.home_goals) +
    Math.abs(pred.away_goals - pred.match.away_goals)
  );
};

const displayScore = (goals: number | null): string | number => {
  if (goals === null) {
    return '-';
  }
  return goals;
};

const ResultsTable: React.FC<ResultsTableResults> = ({ predictions }) => {
  const [showAll, setShowAll] = useState<boolean>(false);
  const [predsToShow, setPredsToShow] = useState<UserPrediction[]>([]);

  const firstDate =
    predictions.length > 0 ? predictions[0].match.match_datetime_utc.slice(0, 10) : null;

  useEffect(() => {
    if (predictions.length === 0) {
      setPredsToShow([]);
      return;
    }

    if (showAll) {
      setPredsToShow(predictions);
    } else {
      setPredsToShow(
        predictions.filter((pred) => pred.match.match_datetime_utc.slice(0, 10) === firstDate)
      );
    }
  }, [showAll, predictions, firstDate]);

  return (
    <div className={styles.container}>
      <div className={styles.tableTitle}>Results</div>
      <table className={styles.table}>
        <thead>
          <tr>
            <th className={styles.th}></th>
            <th className={styles.th}>Predicted</th>
            <th className={styles.th}>Score</th>
            <th className={styles.th}>Points</th>
          </tr>
        </thead>
        <tbody>
          {predsToShow.map((prediction, index) => (
            <React.Fragment key={prediction.prediction_id || index}>
              <tr>
                <td colSpan={4}>
                  <hr className={styles.hr} />
                </td>
              </tr>
              <tr>
                <td className={styles.tableElement}>{prediction.match.home}</td>
                <td className={styles.tableElement}>{displayScore(prediction.home_goals)}</td>
                <td className={styles.tableElement}>{displayScore(prediction.match.home_goals)}</td>
                <td className={styles.tableElement} rowSpan={2}>
                  {calculateMatchPoints(prediction)}
                </td>
              </tr>
              <tr>
                <td className={styles.tableElement}>{prediction.match.away}</td>
                <td className={styles.tableElement}>{displayScore(prediction.away_goals)}</td>
                <td className={styles.tableElement}>{displayScore(prediction.match.away_goals)}</td>
              </tr>
            </React.Fragment>
          ))}
        </tbody>
      </table>
      {!showAll && predictions.length > 0 && (
        <button onClick={() => setShowAll(true)} className={styles.button}>
          {'Load all'}
        </button>
      )}
    </div>
  );
};

export default ResultsTable;
