import React from 'react';
import { useQueries } from 'react-query';

import PointsTable from './PointsTable';
import UpcomingMatches from './UpcomingMatches';
import Header from '../shared/Header';
import Loading from '../shared/Loading';
import Error from '../shared/Error';

import { getSessionUserPoints, getUpcomingMatches, getSessionUser } from '@/lib/requests';
import styles from '@/styles/HomePage.module.css'
import type { LeaderboardPoints } from '@/types/points';
import type { MatchWithoutGoals } from '@/types/match';
import type { SessionUser } from '@/types/user';

interface HomePageProps {}

const HomePage: React.FC<HomePageProps> = ({}) => {
  const queryResults = useQueries([
    {
      queryKey: 'sessionUserPoints',
      queryFn: getSessionUserPoints,
      refetchOnWindowFocus: false
    },
    {
      queryKey: 'upcomingMatches',
      queryFn: getUpcomingMatches,
      refetchOnWindowFocus: false
    },
    {
      queryKey: 'sessionUser',
      queryFn: getSessionUser,
      refetchOnWindowFocus: false,
    }
  ]);
  
  if (queryResults.some((result) => result.isLoading)) {
    return <Loading />
  };

  if (queryResults.some((result) => result.isError)) {
    return <Error />
  };

  const sessionUserPoints: LeaderboardPoints = queryResults[0].data || {
    points: 0,
    correct_scores: 0,
    largest_error: 0,
    position: null,
    // user: {
    //   username: '',
    //   is_admin: false
    // }
  };
  const upcomingMatches: MatchWithoutGoals[] = queryResults[1].data || [];
  const user: SessionUser = queryResults[2].data || {
    username: '',
    is_admin: false
  }

  return (
    <div>
      <Header 
        isAdmin={user.is_admin}
      />
      <PointsTable 
        username={user.username}
        points={sessionUserPoints.points}
        correctScores={sessionUserPoints.correct_scores}
        largestError={sessionUserPoints.largest_error}
        position={sessionUserPoints.position}
      />
      <UpcomingMatches 
        matchData={upcomingMatches}
      />
    </div>
  )
}

export default HomePage;