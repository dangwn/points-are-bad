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
    <div className={styles.upcomingMatchesContainer}>
      <div className={styles.upcomingMatchesTableTitle}>Upcoming Fixtures</div>
      <div className={styles.matchDayFilterRow}>
        <select
          id="matchDayFilter"
          className={styles.matchDayFilterSelect}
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
      <table className={styles.upcomingMatchesTable}>
        <thead>
          <tr>
            <th className={styles.upcomingMatchesTh}>Home</th>
            <th className={styles.upcomingMatchesTh}></th>
            <th className={styles.upcomingMatchesTh}>Away</th>
          </tr>
        </thead>
        <tbody>
          {matchData.length === 0 && (
            <tr>
              <td className={styles.upcomingMatchesTableElement} colSpan={3}>
                No upcoming fixtures found.
              </td>
            </tr>
          )}
          {matchData.map((match, index) => (
            <tr key={index}>
              <td className={styles.upcomingMatchesTableElement}>{match.home}</td>
              <td className={styles.upcomingMatchesTableElement}>{`${toLocalDateFromUTC(
                match.match_date,
                match.match_time_utc
              )} ${toLocalTimeFromUTC(match.match_date, match.match_time_utc)}`}</td>
              <td className={styles.upcomingMatchesTableElement}>{match.away}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
};

export default UpcomingMatches;
