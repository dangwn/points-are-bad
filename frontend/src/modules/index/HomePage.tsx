import React, { useMemo, useState } from 'react';
import { useQuery } from 'react-query';

import PointsTable from './PointsTable';
import UpcomingMatches from './UpcomingMatches';
import Header from '../shared/Header';
import Loading from '../shared/Loading';
import Error from '../shared/Error';

import {
  getMatchDaySelection,
  getSessionUserPoints,
  getSessionUser,
  getUpcomingMatches
} from '@/lib/requests';
import styles from '@/styles/HomePage.module.css'
import type { MatchDaySelection, MatchWithoutGoals } from '@/types/match';
import type { LeaderboardPoints } from '@/types/points';
import type { SessionUser } from '@/types/user';

interface HomePageProps {}

const HomePage: React.FC<HomePageProps> = ({}) => {
  const [selectedMatchDay, setSelectedMatchDay] = useState<number|null>(null);

  const sessionUserPointsQuery = useQuery('sessionUserPoints', getSessionUserPoints, {
    refetchOnWindowFocus: false
  });

  const sessionUserQuery = useQuery('sessionUser', getSessionUser, {
    refetchOnWindowFocus: false
  });

  const matchDaySelectionQuery = useQuery('matchDaySelection', getMatchDaySelection, {
    refetchOnWindowFocus: false,
    onSuccess: (selection: MatchDaySelection) => {
      if (selectedMatchDay === null) {
        setSelectedMatchDay(selection.selected_match_day);
      }
    }
  });

  const upcomingMatchesQuery = useQuery(
    ['upcomingMatches', selectedMatchDay],
    async () => {
      if (selectedMatchDay === null) {
        return [] as MatchWithoutGoals[];
      }
      return getUpcomingMatches(selectedMatchDay);
    },
    {
      refetchOnWindowFocus: false,
      enabled: matchDaySelectionQuery.isSuccess
    }
  );

  const matchDaySelection: MatchDaySelection = matchDaySelectionQuery.data || {
    current_match_day: null,
    next_match_day: null,
    selected_match_day: null
  };

  const availableMatchDays: number[] = useMemo(() => {
    const all = [
      matchDaySelection.current_match_day,
      matchDaySelection.next_match_day,
      selectedMatchDay
    ].filter((v): v is number => v !== null);

    return Array.from(new Set(all)).sort((a, b) => a - b);
  }, [matchDaySelection.current_match_day, matchDaySelection.next_match_day, selectedMatchDay]);

  if (
    sessionUserPointsQuery.isLoading ||
    sessionUserQuery.isLoading ||
    matchDaySelectionQuery.isLoading ||
    upcomingMatchesQuery.isLoading
  ) {
    return <Loading />
  };

  if (
    sessionUserPointsQuery.isError ||
    sessionUserQuery.isError ||
    matchDaySelectionQuery.isError ||
    upcomingMatchesQuery.isError
  ) {
    return <Error />
  };

  const sessionUserPoints: LeaderboardPoints = sessionUserPointsQuery.data || {
    points: 0,
    correct_scores: 0,
    largest_error: 0,
    position: null,
    // user: {
    //   username: '',
    //   is_admin: false
    // }
  };
  const upcomingMatches: MatchWithoutGoals[] = upcomingMatchesQuery.data || [];
  const user: SessionUser = sessionUserQuery.data || {
    username: '',
    is_admin: false
  };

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
        selectedMatchDay={selectedMatchDay}
        availableMatchDays={availableMatchDays}
        onChangeMatchDay={setSelectedMatchDay}
      />
    </div>
  )
}

export default HomePage;
