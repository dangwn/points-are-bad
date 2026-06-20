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

const NEXT_48_HOURS_MS = 48 * 60 * 60 * 1000;

const isKickoffWithinWindowUTC = (
  match: MatchWithoutGoals,
  nowUTC: Date,
  windowMs: number
): boolean => {
  const kickoffTimestamp = Date.parse(match.match_datetime_utc);
  if (Number.isNaN(kickoffTimestamp)) {
    return false;
  }

  const timeUntilKickoff = kickoffTimestamp - nowUTC.getTime();
  return timeUntilKickoff >= 0 && timeUntilKickoff <= windowMs;
};

const HomePage: React.FC<HomePageProps> = ({}) => {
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
    let cancelled = false;

    const fetchUpcomingMatchDays = async () => {
      if (!allMatchDaysQuery.data) {
        return;
      }

      const missingMatchDays = allMatchDaysQuery.data.upcoming_matchdays.filter(
        (matchDay) => !matchesByDay[matchDay]
      );
      if (missingMatchDays.length === 0) {
        return;
      }

      setIsMatchesByDayLoading(true);
      setIsMatchesByDayError(false);

      try {
        const results = await Promise.all(
          missingMatchDays.map(async (matchDay) => {
            const payload = await getMatchesByMatchDay(matchDay);
            return { matchDay, payload };
          })
        );

        if (!cancelled) {
          setMatchesByDay((prev) => {
            const next = { ...prev };
            results.forEach(({ matchDay, payload }) => {
              next[matchDay] = payload;
            });
            return next;
          });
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

    fetchUpcomingMatchDays();

    return () => {
      cancelled = true;
    };
  }, [allMatchDaysQuery.data, matchesByDay]);

  const allMatchDays: AllMatchDays = allMatchDaysQuery.data || {
    complete_matchdays: [],
    upcoming_matchdays: [],
  };

  const cutoffHoursBefore: number = predictionConfigQuery.data?.prediction_cutoff_hours_before ?? 4;
  const nowUTC: Date = new Date();

  const availableMatchDays: number[] = allMatchDays.upcoming_matchdays.filter((matchDay) => {
    const upcomingForDay: MatchWithoutGoals[] = matchesByDay[matchDay]?.upcoming_matches || [];
    return upcomingForDay.some(
      (match) =>
        isKickoffWithinWindowUTC(match, nowUTC, NEXT_48_HOURS_MS) &&
        isPredictionEditableUTC(match, cutoffHoursBefore, nowUTC)
    );
  });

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
  const user: SessionUser = sessionUserQuery.data || {
    username: '',
    is_admin: false,
  };
  const groupedUpcomingMatches = availableMatchDays
    .map((matchDay) => {
      const matchesForDay: MatchWithoutGoals[] = (matchesByDay[matchDay]?.upcoming_matches || []).filter(
        (match) =>
          isKickoffWithinWindowUTC(match, nowUTC, NEXT_48_HOURS_MS) &&
          isPredictionEditableUTC(match, cutoffHoursBefore, nowUTC)
      );

      return {
        match_day: matchDay,
        matches: matchesForDay,
      };
    })
    .filter((group) => group.matches.length > 0);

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
          matchesByDay={groupedUpcomingMatches}
        />
      </div>
    </div>
  );
};

export default HomePage;
