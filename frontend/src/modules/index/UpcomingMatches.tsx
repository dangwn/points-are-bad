import React from 'react';

import { toLocalDateFromUTC, toLocalTimeFromUTC } from '@/lib/change';
import { MatchWithoutGoals } from '@/types/match';
import styles from '@/styles/HomePage.module.css';

interface UpcomingMatchesProps {
  matchData: MatchWithoutGoals[];
  selectedMatchDay: number | null;
  availableMatchDays: number[];
  onChangeMatchDay: (matchDay: number | null) => void;
}

const UpcomingMatches: React.FC<UpcomingMatchesProps> = ({
  matchData,
  selectedMatchDay,
  availableMatchDays,
  onChangeMatchDay,
}) => {
  return (
    <div className={styles.upcomingSection}>
      <div className={styles.upcomingHeader}>
        <div className={styles.upcomingTitle}>Upcoming</div>
        <select
          className={styles.matchDaySelect}
          value={selectedMatchDay ?? ''}
          disabled={availableMatchDays.length === 0}
          onChange={(e) => {
            const nextValue = e.target.value;
            onChangeMatchDay(nextValue === '' ? null : Number(nextValue));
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
      <div className={styles.matchList}>
        {matchData.length === 0 && (
          <div className={styles.emptyMessage}>No upcoming fixtures found.</div>
        )}
        {matchData.map((match, index) => (
          <div key={index} className={styles.matchCard}>
            <div className={styles.matchHome}>{match.home}</div>
            <div className={styles.matchDateTime}>
              <div className={styles.matchDate}>{toLocalDateFromUTC(match.match_datetime_utc)}</div>
              <div className={styles.matchTime}>{toLocalTimeFromUTC(match.match_datetime_utc)}</div>
            </div>
            <div className={styles.matchAway}>{match.away}</div>
          </div>
        ))}
      </div>
    </div>
  );
};

export default UpcomingMatches;
