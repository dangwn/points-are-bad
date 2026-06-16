import { getAccessToken } from './accessToken';
import { API_HOST } from './constants';

import type { LeaderboardApiResponse, LeaderboardUser } from '../types/leaderboard';
import type {
  AllMatchDays,
  Match,
  MatchDayMatches,
  MatchDaySelection,
  MatchWithoutGoals,
} from '../types/match';
import type { PredictionCutoffConfig } from '../types/config';
import type { LeaderboardPoints } from '../types/points';
import type {
  MatchPredictionMatrix,
  NewPrediction,
  UserPrediction,
  UserPredictionsByMatchDay,
} from '../types/predictions';
import type { Token } from '../types/token';
import type { SessionUser } from '../types/user';

export const createUser = async (
  token: string,
  username: string,
  password: string
): Promise<Token> => {
  const response = await fetch(`${API_HOST}/auth/create`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      accept: 'application/json',
    },
    body: JSON.stringify({
      verification_token: token,
      username: username,
      password: password,
    }),
    credentials: 'include',
  });
  if (!response.ok) {
    throw new Error('Could not create new user.');
  }
  return response.json();
};

export const checkVerificationToken = async (token: string): Promise<boolean> => {
  const response = await fetch(`${API_HOST}/auth/verify/check?token=${encodeURIComponent(token)}`);
  return response.ok;
};

export const deleteCurrentUser = async (): Promise<Response> => {
  const accessToken: string = getAccessToken();
  return await fetch(`${API_HOST}/auth/delete`, {
    method: 'DELETE',
    headers: {
      Authorization: `${accessToken}`,
    },
    credentials: 'include',
  });
};

export const sendVerificationWhatsApp = async (phoneNumber: string): Promise<void> => {
  const response = await fetch(`${API_HOST}/auth/verify`, {
    method: 'POST',
    body: JSON.stringify({
      phone_number: phoneNumber,
    }),
    headers: {
      'Content-Type': 'application/json',
      accept: 'application/json',
    },
  });
  if (!response.ok) {
    if (response.status === 403) {
      let errorMessage = 'Phone number already in use!';
      try {
        const data = await response.json();
        if (data.error) {
          errorMessage = data.error;
        }
      } catch {
        // No JSON body — use default message
      }
      throw new Error(errorMessage);
    } else if (response.status === 400) {
      throw new Error('Phone number invalid or not on WhatsApp');
    }
    throw new Error('Error creating verification token.');
  }
};

export const getLeaderboard = async (
  pageIndex: number,
  pageSize: number
): Promise<LeaderboardApiResponse> => {
  const offset: number = pageIndex * pageSize;
  const response: Response = await fetch(
    `${API_HOST}/points/leaderboard?limit=${pageSize}&offset=${offset}`
  );

  if (!response.ok) {
    return { data: [], hasMore: false, pageIndex: pageIndex };
  }
  const data: LeaderboardUser[] = await response.json();
  if (data.length < pageSize) {
    return { data: data, hasMore: false, pageIndex: pageIndex };
  }
  return { data: data, hasMore: true, pageIndex: pageIndex };
};

export const getSessionUser = async (): Promise<SessionUser> => {
  const accessToken: string = getAccessToken();

  const response: Response = await fetch(`${API_HOST}/auth/display`, {
    headers: {
      Authorization: `${accessToken}`,
    },
  });

  if (!response.ok) {
    throw new Error('Error fetching current user');
  }
  return response.json();
};

export const getSessionUserPoints = async (): Promise<LeaderboardPoints> => {
  const accessToken: string = getAccessToken();

  const response: Response = await fetch(`${API_HOST}/points`, {
    headers: {
      Authorization: `${accessToken}`,
    },
  });

  if (!response.ok) {
    throw new Error('Error fetching user points');
  }
  return response.json();
};

export const getMatchDaySelection = async (): Promise<MatchDaySelection> => {
  const response: Response = await fetch(`${API_HOST}/match/day/current-next`);
  if (!response.ok) {
    throw new Error('Error fetching match day selection');
  }
  return response.json();
};

export const getAllMatchDays = async (): Promise<AllMatchDays> => {
  const response: Response = await fetch(`${API_HOST}/match/day/all`);
  if (!response.ok) {
    throw new Error('Error fetching all match days');
  }
  return response.json();
};

export const getMatchesByMatchDay = async (matchDay: number): Promise<MatchDayMatches> => {
  const queryParamsString: string = new URLSearchParams({
    match_day: String(matchDay),
  }).toString();
  const response: Response = await fetch(`${API_HOST}/match/day?${queryParamsString}`);
  if (!response.ok) {
    throw new Error('Error fetching matches by match day');
  }
  return response.json();
};

export const getPredictionConfig = async (): Promise<PredictionCutoffConfig> => {
  const response: Response = await fetch(`${API_HOST}/prediction/config`);
  if (!response.ok) {
    throw new Error('Error fetching prediction config');
  }
  return response.json();
};

export const getUpcomingMatches = async (matchDay?: number): Promise<MatchWithoutGoals[]> => {
  const todayDateString: string = new Date().toISOString().slice(0, 10);

  const queryParams: Record<string, string> = {
    start_date: todayDateString,
  };
  if (matchDay !== undefined) {
    queryParams.match_day = String(matchDay);
  }
  const queryParamsString: string = new URLSearchParams(queryParams).toString();
  const response: Response = await fetch(`${API_HOST}/match?${queryParamsString}`);
  if (!response.ok) {
    throw new Error('Error fetching upcoming matches');
  }
  return response.json();
};

export const getUserPredictions = async (): Promise<UserPrediction[]> => {
  const accessToken: string = getAccessToken();

  const response = await fetch(`${API_HOST}/prediction`, {
    headers: {
      Authorization: `${accessToken}`,
    },
  });

  if (!response.ok) {
    throw new Error('Error fetching predictions data');
  }
  return response.json();
};

export const getPredictionsByMatchDay = async (
  matchDay: number
): Promise<UserPredictionsByMatchDay> => {
  const accessToken: string = getAccessToken();
  const queryParamsString: string = new URLSearchParams({
    match_day: String(matchDay),
  }).toString();

  const response = await fetch(`${API_HOST}/prediction/day?${queryParamsString}`, {
    headers: {
      Authorization: `${accessToken}`,
    },
  });

  if (!response.ok) {
    throw new Error('Error fetching predictions by match day');
  }
  return response.json();
};

export const getPredictionMatrix = async (matchId: string): Promise<MatchPredictionMatrix> => {
  const accessToken: string = getAccessToken();
  const queryParamsString: string = new URLSearchParams({
    match_id: matchId,
  }).toString();

  const response = await fetch(`${API_HOST}/prediction/matrix?${queryParamsString}`, {
    headers: {
      Authorization: `${accessToken}`,
    },
    credentials: 'include',
  });

  if (!response.ok) {
    throw new Error('Error fetching prediction matrix');
  }

  return response.json();
};

export const getMatchesWithGoals = async (startDate?: string, endDate?: string): Promise<Match> => {
  const queryParams: any = {};
  if (startDate) {
    queryParams['start_date'] = startDate;
  }
  if (endDate) {
    queryParams['end_date'] = endDate;
  }
  const queryParamsString: string = new URLSearchParams(queryParams).toString();

  const response: Response = await fetch(`${API_HOST}/match/full?${queryParamsString}`);
  if (!response.ok) {
    throw new Error('Error fetching upcoming matches');
  }
  return response.json();
};

export const logUserIn = async (username: string, password: string): Promise<Token> => {
  const response: Response = await fetch(`${API_HOST}/auth/login`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      accept: 'application/json',
    },
    body: JSON.stringify({
      username: username,
      password: password,
    }),
    credentials: 'include',
  });

  if (!response.ok) {
    throw new Error('Could not log in');
  }

  return response.json();
};

export const logUserOut = async (): Promise<void> => {
  const accessToken: string = getAccessToken();
  const response: Response = await fetch(`${API_HOST}/auth/logout`, {
    method: 'DELETE',
    headers: {
      Authorization: `${accessToken}`,
    },
    credentials: 'include',
  });
  if (!response.ok) {
    throw new Error('Could not log user out');
  }
};

export const refreshAccessToken = async (): Promise<Token> => {
  const response: Response = await fetch(`${API_HOST}/auth/refresh`, {
    method: 'POST',
    headers: {
      accept: 'application/json',
    },
    credentials: 'include',
  });
  if (!response.ok) {
    throw new Error('Error fetching refreshed access token');
  }
  return response.json();
};

export const updateUsername = async (newUsername: string): Promise<void> => {
  const accessToken: string = getAccessToken();
  const response: Response = await fetch(`${API_HOST}/auth/update/username`, {
    method: 'PUT',
    headers: {
      Authorization: `${accessToken}`,
      accept: 'application/json',
    },
    body: JSON.stringify({ username: newUsername }),
    credentials: 'include',
  });
  if (!response.ok) {
    if (response.status === 409) {
      throw new Error('Username already exists');
    }
    throw new Error('Could not update username');
  }
};

export const updatePassword = async (oldPassword: string, newPassword: string): Promise<void> => {
  const accessToken: string = getAccessToken();

  const response: Response = await fetch(`${API_HOST}/auth/update/password`, {
    method: 'PUT',
    headers: {
      Authorization: `${accessToken}`,
      'Content-Type': 'application/json',
      accept: 'application/json',
    },
    body: JSON.stringify({
      old_password: oldPassword,
      new_password: newPassword,
    }),
    credentials: 'include',
  });
  if (!response.ok) {
    if (response.status === 401) {
      throw new Error('Incorrect password');
    }
    throw new Error('Unable to change password');
  }
};

export const updateUserPredictions = async (newUserPredictions: NewPrediction[]): Promise<void> => {
  const accessToken: string = getAccessToken();
  const requestBody: string = JSON.stringify(newUserPredictions);

  const response = await fetch(`${API_HOST}/prediction`, {
    method: 'PUT',
    headers: {
      Authorization: `${accessToken}`,
      'Content-Type': 'application/json',
    },
    body: requestBody,
    credentials: 'include',
  });

  if (!response.ok) {
    const msg = await response.json();
    console.log('MESSAGE', msg);
    throw new Error('Could not update user predictions');
  }
};
