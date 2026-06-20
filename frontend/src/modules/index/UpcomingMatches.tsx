import React from 'react';

import { toLocalDateFromUTC, toLocalTimeFromUTC } from '@/lib/change';
import { MatchWithoutGoals } from '@/types/match';
import styles from '@/styles/HomePage.module.css';

interface UpcomingMatchesProps {
  matchesByDay: Array<{
    match_day: number;
    matches: MatchWithoutGoals[];
  }>;
}

const UpcomingMatches: React.FC<UpcomingMatchesProps> = ({ matchesByDay }) => {
  return (
    <div className={styles.upcomingSection}>
      <div className={styles.upcomingHeader}>
        <div className={styles.upcomingTitle}>In Next 48hrs</div>
      </div>
      <div className={styles.matchList}>
        {matchesByDay.length === 0 && (
          <div className={styles.emptyMessage}>No upcoming fixtures found.</div>
        )}
        {matchesByDay.map((group) => (
          <div key={group.match_day} className={styles.matchDayGroup}>
            <div className={styles.matchDayHeader}>Match Day {group.match_day}</div>
            {group.matches.map((match, index) => (
              <div key={`${group.match_day}-${match.home}-${match.away}-${index}`} className={styles.matchCard}>
                <div className={styles.matchHome}>{match.home}</div>
                <div className={styles.matchDateTime}>
                  <div className={styles.matchDate}>{toLocalDateFromUTC(match.match_datetime_utc)}</div>
                  <div className={styles.matchTime}>{toLocalTimeFromUTC(match.match_datetime_utc)}</div>
                </div>
                <div className={styles.matchAway}>{match.away}</div>
              </div>
            ))}
          </div>
        ))}
      </div>
    </div>
  );
};

export default UpcomingMatches;
