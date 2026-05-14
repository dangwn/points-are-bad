import React from 'react';
import { useQuery } from 'react-query';

import Header from '../shared/Header';
import withUser from '../auth/withUser';

import { NULL_PREDICTION_PENALTY, QUERY_OPTIONS } from '@/lib/constants';
import { toLocalTimeOfDayFromUTC } from '@/lib/change';
import { getPredictionConfig } from '@/lib/requests';
import type { PredictionCutoffConfig } from '@/types/config';
import styles from '@/styles/RulesPage.module.css';

interface RulesPageProps {
  username: string;
  isAdmin: boolean;
}

const RulesPage: React.FC<RulesPageProps> = ({ isAdmin }) => {
  const { data } = useQuery<PredictionCutoffConfig>(
    'predictionConfig',
    getPredictionConfig,
    QUERY_OPTIONS
  );

  const predictionCutoffTimeUTC: string = data?.prediction_cutoff_time_utc || '00:00';
  const predictionCutoffTimeLocal: string = toLocalTimeOfDayFromUTC(predictionCutoffTimeUTC);

  return (
    <div>
      <Header isAdmin={isAdmin} />
      <main className={styles.container}>
        <section className={styles.card}>
          <h1 className={styles.title}>Rules</h1>
          <p className={styles.intro}>
            Predict match scores before kickoff day closes, keep your total as low as possible, and
            climb the leaderboard.
          </p>

          <h2 className={styles.heading}>How To Play</h2>
          <ul className={styles.list}>
            <li>Enter a home and away score for each match.</li>
            <li>
              Predictions lock at <strong>{predictionCutoffTimeLocal}</strong> (your local time).
            </li>
            <li>Lower points are better.</li>
          </ul>

          <h2 className={styles.heading}>How Points Work</h2>
          <p className={styles.bodyText}>
            For each match, your points are how far your prediction is from the real score. We
            compare both teams, then add the two gaps together.
          </p>
          <p className={styles.bodyText}>
            Exact prediction = <strong>0 points</strong> (best possible result).
          </p>

          <h3 className={styles.subHeading}>Example</h3>
          <p className={styles.bodyText}>
            You predict <strong>2-1</strong>. The match ends <strong>1-1</strong>.
          </p>
          <ul className={styles.list}>
            <li>Home team gap: 1 goal</li>
            <li>Away team gap: 0 goals</li>
            <li>
              Total for that match: <strong>1 point</strong>
            </li>
          </ul>

          <h2 className={styles.heading}>Missed Predictions</h2>
          <p className={styles.bodyText}>
            If you do not submit a prediction for a match, you receive a fixed penalty of{' '}
            <strong className={styles.penalty}>{NULL_PREDICTION_PENALTY}</strong> points for that
            match.
          </p>

          <h2 className={styles.heading}>Penalty Predictions</h2>
          <p className={styles.bodyText}>
            Some matches (e.g. knockout rounds) may go to penalties. When a match is marked as
            eligible for penalties, you will see a checkbox in your predictions.
          </p>
          <ul className={styles.list}>
            <li>Tick the box if you think the match will go to penalties.</li>
            <li>
              If your penalty prediction is wrong, you receive{' '}
              <strong className={styles.penalty}>+1 point</strong> on top of your score prediction
              points.
            </li>
            <li>
              A prediction is only counted as a <strong>correct score</strong> (0 points) if you
              also get the penalty prediction right.
            </li>
          </ul>

          <h3 className={styles.subHeading}>Example</h3>
          <p className={styles.bodyText}>
            You predict <strong>1-1</strong> with penalties. The match ends <strong>1-1</strong> but
            without penalties.
          </p>
          <ul className={styles.list}>
            <li>Score gap: 0 points</li>
            <li>Penalty prediction wrong: +1 point</li>
            <li>
              Total: <strong>1 point</strong> (not a correct score)
            </li>
          </ul>

          <h2 className={styles.heading}>Leaderboard Ordering</h2>
          <p className={styles.bodyText}>
            If players are close, the leaderboard is sorted using these tiebreakers in order:
          </p>
          <ol className={`${styles.list} ${styles.orderedList}`}>
            <li>
              <strong>Points</strong> (lowest)
            </li>
            <li>
              <strong>Correct Scores</strong> (highest)
            </li>
            <li>
              <strong>Largest Error</strong> (lowest)
            </li>
          </ol>
        </section>
      </main>
    </div>
  );
};

export default withUser(RulesPage);
