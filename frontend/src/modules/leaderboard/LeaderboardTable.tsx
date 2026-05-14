import { FC } from 'react';
import { useInfiniteQuery } from 'react-query';

import { getLeaderboard } from '@/lib/requests';
import type { LeaderboardUser } from '@/types/leaderboard';
import styles from '@/styles/LeaderboardPage.module.css';

interface LeaderboardTableProps {
  limit: number;
  currentUsername: string;
}

const LeaderboardTable: FC<LeaderboardTableProps> = ({ limit, currentUsername }) => {
  const { data, fetchNextPage, hasNextPage, isFetchingNextPage } = useInfiniteQuery(
    'leaderboard',
    ({ pageParam = 0 }) => getLeaderboard(pageParam, limit),
    {
      getNextPageParam: (lastPage) => {
        const hasMore = lastPage.hasMore;

        return hasMore ? lastPage.pageIndex + 1 : undefined;
      },
      refetchOnWindowFocus: false,
    }
  );

  const users: LeaderboardUser[] = data ? data.pages.flatMap((page) => page.data) : [];

  return (
    <div className={styles.container}>
      <h2 className={styles.pageTitle}>Leaderboard</h2>

      <div className={styles.columnHeaders}>
        <span className={styles.colPosition}>#</span>
        <span className={styles.colPlayer}>PLAYER</span>
        <span className={styles.colPts}>PTS</span>
        <span className={styles.colCs}>CS</span>
        <span className={styles.colLe}>LE</span>
      </div>

      <div className={styles.rows}>
        {users.map((leaderboardUser, index) => {
          const isCurrentUser = leaderboardUser.username === currentUsername;
          const isFirst = leaderboardUser.position === 1;

          return (
            <div
              key={index}
              className={`${styles.row} ${isCurrentUser ? styles.rowCurrentUser : ''}`}
            >
              <span className={`${styles.position} ${isFirst ? styles.positionFirst : ''}`}>
                {leaderboardUser.position ? leaderboardUser.position : '-'}
              </span>
              <span className={styles.playerName}>
                {leaderboardUser.username.length > 15
                  ? leaderboardUser.username.substring(0, 12) + '...'
                  : leaderboardUser.username}
              </span>
              <span className={`${styles.points} ${isFirst ? styles.pointsLeader : ''}`}>
                {leaderboardUser.points}
              </span>
              <span className={styles.cs}>{leaderboardUser.correct_scores}</span>
              <span className={styles.le}>{leaderboardUser.largest_error}</span>
            </div>
          );
        })}
      </div>

      {hasNextPage && (
        <button
          onClick={() => fetchNextPage()}
          disabled={isFetchingNextPage}
          className={styles.button}
        >
          {isFetchingNextPage ? 'Loading more...' : 'Load More'}
        </button>
      )}
    </div>
  );
};

export default LeaderboardTable;
