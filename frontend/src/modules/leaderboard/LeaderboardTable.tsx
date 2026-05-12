import { FC, useEffect, useState } from 'react';
import { useInfiniteQuery } from 'react-query';

import { getLeaderboard } from '@/lib/requests';
import type { LeaderboardUser } from '@/types/leaderboard';
import styles from '@/styles/LeaderboardPage.module.css';

interface LeaderboardTableProps {
  limit: number;
}

// interface HomeProps extends LeaderboardTableProps {
//   initialDeviceType: 'mobile' | 'tablet' | 'desktop';
// }

const LeaderboardTable: FC<LeaderboardTableProps> = ({ limit }) => {
  const [windowWidth, setWindowWidth] = useState<number>(400);
  const [shortHeaders, setShortHeaders] = useState<boolean>(false);

  useEffect(() => {
    const handleResize = () => {
      setWindowWidth(window.innerWidth);
    };

    if (typeof window !== 'undefined') {
      handleResize();
      window.addEventListener('resize', handleResize);

      return () => {
        window.removeEventListener('resize', handleResize);
      };
    }
  }, []);

  useEffect(() => {
    if (windowWidth < 400) {
      setShortHeaders(true);
    } else {
      setShortHeaders(false);
    }
  }, [windowWidth]);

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
      <h2 className={styles.tableTitle}>Leaderboard</h2>
      <table className={styles.table}>
        <thead>
          {shortHeaders ? (
            <tr>
              <th className={styles.th}></th>
              <th className={styles.th}>Pt</th>
              <th className={styles.th}>CS</th>
              <th className={styles.th}>LE</th>
              <th className={styles.th}>Po</th>
            </tr>
          ) : (
            <tr>
              <th className={styles.th}></th>
              <th className={styles.th}>Points</th>
              <th className={styles.th}>Correct Scores</th>
              <th className={styles.th}>Largest Error</th>
              <th className={styles.th}>Position</th>
            </tr>
          )}
        </thead>
        <tbody>
          {users.map((leadboardUser, index) => (
            <tr key={index}>
              <td className={styles.tableElement}>
                {leadboardUser?.username.length > 15
                  ? leadboardUser?.username.substring(0, 12) + '...'
                  : leadboardUser?.username}
              </td>
              <td className={styles.tableElement}>{leadboardUser?.points}</td>
              <td className={styles.tableElement}>{leadboardUser?.correct_scores}</td>
              <td className={styles.tableElement}>{leadboardUser?.largest_error}</td>
              <td className={styles.tableElement}>
                {leadboardUser?.position ? leadboardUser.position : '-'}
              </td>
            </tr>
          ))}
        </tbody>
      </table>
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

// export const getDeviceType = (userAgent: string): 'mobile' | 'tablet' | 'desktop' => {
//   if (/mobile/i.test(userAgent)) {
//     return 'mobile';
//   }
//   if (/tablet/i.test(userAgent)) {
//     return 'tablet';
//   }
//   return 'desktop';
// };

// export const getServerSideProps: GetServerSideProps = async (context) => {
//   const userAgent = context.req.headers['user-agent'] || '';
//   const initialDeviceType = getDeviceType(userAgent);

//   console.log("USER AGENT:", userAgent)

//   return {
//     props: {
//       limit: 10,
//       initialDeviceType,
//     },
//   };
// };

export default LeaderboardTable;
