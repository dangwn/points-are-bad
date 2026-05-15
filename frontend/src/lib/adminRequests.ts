import type { MatchWithId, MatchWithoutGoals } from '../types/match';
import type { PredictionCutoffConfig } from '../types/config';
import type { Team, NewTeam } from '../types/team';
import type { AdminCreateUserPayload, AdminUser, AdminUsersApiResponse } from '../types/user';
import { getAccessToken } from './accessToken';
import { API_HOST } from './constants';

export const getFullMatches = async (
  startDate?: string,
  endDate?: string
): Promise<MatchWithId[]> => {
  const accessToken: string = getAccessToken();
  const queryParams: any = {};
  if (startDate) {
    queryParams['start_date'] = startDate;
  }
  if (endDate) {
    queryParams['end_date'] = endDate;
  }
  const queryParamsString: string = new URLSearchParams(queryParams).toString();

  const response: Response = await fetch(`${API_HOST}/match/full?${queryParamsString}`, {
    headers: {
      Authorization: `${accessToken}`,
      'Content-Type': 'application/json',
    },
    credentials: 'include',
  });

  if (!response.ok) {
    throw new Error('Error fetching upcoming matches');
  }

  return response.json();
};

export const getFullMatchesByMatchDay = async (matchDay: number): Promise<MatchWithId[]> => {
  const accessToken: string = getAccessToken();
  const queryParamsString: string = new URLSearchParams({
    match_day: String(matchDay),
  }).toString();
  const response: Response = await fetch(`${API_HOST}/match/full/day?${queryParamsString}`, {
    headers: {
      Authorization: `${accessToken}`,
      'Content-Type': 'application/json',
    },
    credentials: 'include',
  });

  if (!response.ok) {
    throw new Error('Error fetching matches for match day');
  }

  return response.json();
};

export const createMatch = async (match: MatchWithoutGoals): Promise<MatchWithId> => {
  const accessToken: string = getAccessToken();
  const requestBody: string = JSON.stringify(match);

  const response: Response = await fetch(`${API_HOST}/match`, {
    method: 'POST',
    headers: {
      Authorization: `${accessToken}`,
      'Content-Type': 'application/json',
      accept: 'application/json',
    },
    body: requestBody,
    credentials: 'include',
  });
  if (!response.ok) {
    throw new Error('Could not create match');
  }

  return response.json();
};

export const updateMatch = async (match: MatchWithId): Promise<MatchWithId> => {
  const accessToken: string = getAccessToken();
  const requestBody: string = JSON.stringify(match);

  const response: Response = await fetch(`${API_HOST}/match`, {
    method: 'PUT',
    headers: {
      Authorization: `${accessToken}`,
      'Content-Type': 'application/json',
    },
    body: requestBody,
    credentials: 'include',
  });
  if (!response.ok) {
    throw new Error('Could not update matches');
  }

  return response.json();
};

export const updatePoints = async (): Promise<void> => {
  const accessToken: string = getAccessToken();

  const response: Response = await fetch(`${API_HOST}/points/calculate`, {
    method: 'POST',
    headers: {
      Authorization: `${accessToken}`,
      accept: '*/*',
    },
    credentials: 'include',
  });

  if (!response.ok) {
    throw new Error('Could not update points');
  }
};

export const deleteMatch = async (matchId: string): Promise<void> => {
  const accessToken: string = getAccessToken();

  const response: Response = await fetch(`${API_HOST}/match?match_id=${matchId}`, {
    method: 'DELETE',
    headers: {
      Authorization: `${accessToken}`,
      accept: '*/*',
    },
    credentials: 'include',
  });

  if (!response.ok) {
    throw new Error('Could not delete match');
  }
};

export const getAdminUsers = async (
  pageIndex: number,
  pageSize: number,
  search: string
): Promise<AdminUsersApiResponse> => {
  const accessToken: string = getAccessToken();
  const offset: number = pageIndex * pageSize;
  const queryParamsString: string = new URLSearchParams({
    limit: String(pageSize),
    offset: String(offset),
    search,
  }).toString();

  const response: Response = await fetch(`${API_HOST}/admin/users?${queryParamsString}`, {
    headers: {
      Authorization: `${accessToken}`,
      accept: 'application/json',
    },
    credentials: 'include',
  });

  if (!response.ok) {
    throw new Error('Error fetching admin users');
  }

  const data: AdminUser[] = await response.json();
  return {
    data,
    hasMore: data.length >= pageSize,
    pageIndex,
  };
};

export const updateAdminUserPassword = async (
  phoneNumber: string,
  newPassword: string
): Promise<void> => {
  const accessToken: string = getAccessToken();
  const response: Response = await fetch(`${API_HOST}/admin/users/password`, {
    method: 'PUT',
    headers: {
      Authorization: `${accessToken}`,
      'Content-Type': 'application/json',
      accept: 'application/json',
    },
    body: JSON.stringify({
      phone_number: phoneNumber,
      new_password: newPassword,
    }),
    credentials: 'include',
  });

  if (!response.ok) {
    if (response.status === 400) {
      throw new Error('Invalid phone number or password format');
    }
    if (response.status === 403) {
      throw new Error('Unable to update password for this user');
    }
    if (response.status === 401) {
      throw new Error('Admin access required');
    }
    throw new Error('Unable to change user password');
  }
};

export const createAdminUser = async (payload: AdminCreateUserPayload): Promise<AdminUser> => {
  const accessToken: string = getAccessToken();
  const response: Response = await fetch(`${API_HOST}/admin/users`, {
    method: 'POST',
    headers: {
      Authorization: `${accessToken}`,
      'Content-Type': 'application/json',
      accept: 'application/json',
    },
    body: JSON.stringify(payload),
    credentials: 'include',
  });

  if (!response.ok) {
    if (response.status === 400) {
      throw new Error('Please provide valid username, phone number, and password');
    }
    if (response.status === 401) {
      throw new Error('Admin access required');
    }
    if (response.status === 403) {
      throw new Error('Could not create user (phone number or username may already exist)');
    }
    throw new Error('Unable to create user');
  }

  return response.json();
};

export const getPredictionConfig = async (): Promise<PredictionCutoffConfig> => {
  const response: Response = await fetch(`${API_HOST}/prediction/config`, {
    headers: {
      accept: 'application/json',
    },
    credentials: 'include',
  });

  if (!response.ok) {
    throw new Error('Could not fetch prediction cutoff configuration');
  }

  return response.json();
};

export const updatePredictionCutoff = async (
  predictionCutoffHoursBefore: number
): Promise<PredictionCutoffConfig> => {
  const accessToken: string = getAccessToken();
  const response: Response = await fetch(`${API_HOST}/admin/matches/cutoff`, {
    method: 'PUT',
    headers: {
      Authorization: `${accessToken}`,
      'Content-Type': 'application/json',
      accept: 'application/json',
    },
    body: JSON.stringify({
      prediction_cutoff_hours_before: predictionCutoffHoursBefore,
    }),
    credentials: 'include',
  });

  if (!response.ok) {
    if (response.status === 400) {
      throw new Error('Cutoff hours must be a non-negative whole number');
    }
    if (response.status === 401) {
      throw new Error('Admin access required');
    }
    throw new Error('Could not update prediction cutoff');
  }

  return response.json();
};

export const updateNewUserAcceptance = async (
  acceptNewUsers: boolean
): Promise<PredictionCutoffConfig> => {
  const accessToken: string = getAccessToken();
  const response: Response = await fetch(`${API_HOST}/admin/users/acceptance`, {
    method: 'PUT',
    headers: {
      Authorization: `${accessToken}`,
      'Content-Type': 'application/json',
      accept: 'application/json',
    },
    body: JSON.stringify({
      accept_new_users: acceptNewUsers,
    }),
    credentials: 'include',
  });

  if (!response.ok) {
    if (response.status === 400) {
      throw new Error('Invalid request');
    }
    if (response.status === 401) {
      throw new Error('Admin access required');
    }
    throw new Error('Could not update signup acceptance');
  }

  return response.json();
};

export const getAllTeams = async (): Promise<Team[]> => {
  const accessToken: string = getAccessToken();
  const response: Response = await fetch(`${API_HOST}/admin/teams`, {
    headers: {
      Authorization: `${accessToken}`,
      accept: 'application/json',
    },
    credentials: 'include',
  });

  if (!response.ok) {
    throw new Error('Error fetching teams');
  }

  return response.json();
};

export const createTeam = async (team: NewTeam): Promise<Team> => {
  const accessToken: string = getAccessToken();
  const response: Response = await fetch(`${API_HOST}/admin/teams`, {
    method: 'POST',
    headers: {
      Authorization: `${accessToken}`,
      'Content-Type': 'application/json',
      accept: 'application/json',
    },
    body: JSON.stringify(team),
    credentials: 'include',
  });

  if (!response.ok) {
    throw new Error('Could not create team');
  }

  return response.json();
};

export const updateTeam = async (team: Team): Promise<Team> => {
  const accessToken: string = getAccessToken();
  const response: Response = await fetch(`${API_HOST}/admin/teams`, {
    method: 'PUT',
    headers: {
      Authorization: `${accessToken}`,
      'Content-Type': 'application/json',
      accept: 'application/json',
    },
    body: JSON.stringify(team),
    credentials: 'include',
  });

  if (!response.ok) {
    throw new Error('Could not update team');
  }

  return response.json();
};

export const deleteTeam = async (teamId: string): Promise<void> => {
  const accessToken: string = getAccessToken();
  const response: Response = await fetch(`${API_HOST}/admin/teams?team_id=${teamId}`, {
    method: 'DELETE',
    headers: {
      Authorization: `${accessToken}`,
      accept: '*/*',
    },
    credentials: 'include',
  });

  if (!response.ok) {
    throw new Error('Could not delete team');
  }
};

export const uploadTeamsCSV = async (
  file: File
): Promise<{ upserted: number; skipped: number; errors: string[] }> => {
  const accessToken: string = getAccessToken();
  const formData = new FormData();
  formData.append('file', file);

  const response: Response = await fetch(`${API_HOST}/admin/teams/upload`, {
    method: 'POST',
    headers: {
      Authorization: `${accessToken}`,
      accept: 'application/json',
    },
    body: formData,
    credentials: 'include',
  });

  if (!response.ok) {
    throw new Error('Could not upload teams CSV');
  }

  return response.json();
};
