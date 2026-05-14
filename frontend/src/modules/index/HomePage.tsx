import React, { useEffect, useState } from 'react';
import { useQuery } from 'react-query';

import PointsTable from './PointsTable';
import UpcomingMatches from './UpcomingMatches';
import Header from '../shared/Header';
import Loading from '../shared/Loading';
import Error from '../shared/Error';

import {
  getAllMatchDays,
  getMatchesByMatchDay,
  getPredictionConfig,
  getSessionUserPoints,
  getSessionUser,
} from '@/lib/requests';
import { isPredictionEditableUTC } from '@/lib/predictionWindow';
import styles from '@/styles/HomePage.module.css';
import type { PredictionCutoffConfig } from '@/types/config';
import type { AllMatchDays, MatchDayMatches, MatchWithoutGoals } from '@/types/match';
import type { LeaderboardPoints } from '@/types/points';
import type { SessionUser } from '@/types/user';

interface HomePageProps {}

const HomePage: React.FC<HomePageProps> = ({}) => {
  const [selectedMatchDay, setSelectedMatchDay] = useState<number | null>(null);
  const [matchesByDay, setMatchesByDay] = useState<Record<number, MatchDayMatches>>({});
  const [isMatchesByDayLoading, setIsMatchesByDayLoading] = useState<boolean>(false);
  const [isMatchesByDayError, setIsMatchesByDayError] = useState<boolean>(false);

  const sessionUserPointsQuery = useQuery('sessionUserPoints', getSessionUserPoints, {
    refetchOnWindowFocus: false,
  });

  const sessionUserQuery = useQuery('sessionUser', getSessionUser, {
    refetchOnWindowFocus: false,
  });

  const allMatchDaysQuery = useQuery('allMatchDays', getAllMatchDays, {
    refetchOnWindowFocus: false,
  });

  const predictionConfigQuery = useQuery<PredictionCutoffConfig>(
    'predictionConfig',
    getPredictionConfig,
    {
      refetchOnWindowFocus: false,
    }
  );

  useEffect(() => {
    if (!allMatchDaysQuery.data) {
      return;
    }

    const upcomingMatchDays = allMatchDaysQuery.data.upcoming_matchdays;
    if (upcomingMatchDays.length === 0) {
      if (selectedMatchDay !== null) {
        setSelectedMatchDay(null);
      }
      return;
    }

    if (selectedMatchDay === null || !upcomingMatchDays.includes(selectedMatchDay)) {
      setSelectedMatchDay(upcomingMatchDays[0]);
    }
  }, [allMatchDaysQuery.data, selectedMatchDay]);

  useEffect(() => {
    let cancelled = false;

    const fetchMatchDayData = async () => {
      if (selectedMatchDay === null || matchesByDay[selectedMatchDay]) {
        return;
      }

      setIsMatchesByDayLoading(true);
      setIsMatchesByDayError(false);
      try {
        const payload = await getMatchesByMatchDay(selectedMatchDay);
        if (!cancelled) {
          setMatchesByDay((prev) => ({
            ...prev,
            [selectedMatchDay]: payload,
          }));
        }
      } catch {
        if (!cancelled) {
          setIsMatchesByDayError(true);
        }
      } finally {
        if (!cancelled) {
          setIsMatchesByDayLoading(false);
        }
      }
    };

    fetchMatchDayData();

    return () => {
      cancelled = true;
    };
  }, [selectedMatchDay, matchesByDay]);

  const allMatchDays: AllMatchDays = allMatchDaysQuery.data || {
    complete_matchdays: [],
    upcoming_matchdays: [],
  };

  const availableMatchDays: number[] = allMatchDays.upcoming_matchdays;

  if (
    sessionUserPointsQuery.isLoading ||
    sessionUserQuery.isLoading ||
    allMatchDaysQuery.isLoading ||
    predictionConfigQuery.isLoading ||
    isMatchesByDayLoading
  ) {
    return <Loading />;
  }

  if (
    sessionUserPointsQuery.isError ||
    sessionUserQuery.isError ||
    allMatchDaysQuery.isError ||
    predictionConfigQuery.isError ||
    isMatchesByDayError
  ) {
    return <Error />;
  }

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
  const upcomingMatches: MatchWithoutGoals[] =
    selectedMatchDay === null ? [] : matchesByDay[selectedMatchDay]?.upcoming_matches || [];
  const predictionCutoffTimeUTC: string =
    predictionConfigQuery.data?.prediction_cutoff_time_utc || '00:00';
  const user: SessionUser = sessionUserQuery.data || {
    username: '',
    is_admin: false,
  };

  const nowUTC: Date = new Date();
  const editableUpcomingMatches: MatchWithoutGoals[] = upcomingMatches.filter((match) =>
    isPredictionEditableUTC(match, predictionCutoffTimeUTC, nowUTC)
  );

  return (
    <div>
      <Header isAdmin={user.is_admin} />
      <div className={styles.pageContainer}>
        <PointsTable
          username={user.username}
          points={sessionUserPoints.points}
          correctScores={sessionUserPoints.correct_scores}
          largestError={sessionUserPoints.largest_error}
          position={sessionUserPoints.position}
        />
        <UpcomingMatches
          matchData={editableUpcomingMatches}
          selectedMatchDay={selectedMatchDay}
          availableMatchDays={availableMatchDays}
          onChangeMatchDay={setSelectedMatchDay}
        />
      </div>
    </div>
  );
};

export default HomePage;
