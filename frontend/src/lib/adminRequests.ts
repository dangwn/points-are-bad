import type { MatchWithId, MatchWithoutGoals } from '../types/match';
import type {
  AdminCreateUserPayload,
  AdminUser,
  AdminUsersApiResponse,
  WhatsAppAuthStatus,
  WhatsAppPairCode,
} from '../types/user';
import { getAccessToken } from './accessToken';
import { API_HOST } from './constants';

export const getFullMatches = async (startDate?: string, endDate?: string): Promise<MatchWithId[]> => {
  const accessToken: string = getAccessToken();
  const queryParams: any = {}
  if (startDate) {
    queryParams['start_date'] = startDate;
  };
  if (endDate) {
    queryParams['end_date'] = endDate;
  };
  const queryParamsString: string = new URLSearchParams(queryParams).toString();

  const response: Response = await fetch(
    `${API_HOST}/match/full?${queryParamsString}`,
    {
      headers: {
        'Authorization': `${accessToken}`,
        'Content-Type': 'application/json'
      },
      credentials: 'include'
    }
  );

  if (!response.ok){
    throw new Error('Error fetching upcoming matches');
  };

  return response.json();
}

export const createMatch = async (match: MatchWithoutGoals): Promise<MatchWithId> => {
  const accessToken: string = getAccessToken();
  const requestBody: string = JSON.stringify(match);

  const response: Response = await fetch(`${API_HOST}/match`, {
    method: 'POST',
    headers: {
      'Authorization': `${accessToken}`,
      'Content-Type': 'application/json',
      'accept': 'application/json'
    },
    body: requestBody,
    credentials: 'include',
  });
  if (!response.ok) {
    throw new Error('Could not create match');
  };

  return response.json();
}

export const updateMatch = async (match: MatchWithId): Promise<MatchWithId> => {
  const accessToken: string = getAccessToken();
  const requestBody: string = JSON.stringify(match);

  const response: Response = await fetch(`${API_HOST}/match`, {
    method: 'PUT',
    headers: {
      'Authorization': `${accessToken}`,
      'Content-Type': 'application/json',
    },
    body: requestBody,
    credentials: 'include',
  });
  if (!response.ok) {
    throw new Error('Could not update matches');
  };

  return response.json();
}

export const updatePoints = async (): Promise<void> => {
  const accessToken: string = getAccessToken();

  const response: Response = await fetch(
    `${API_HOST}/points/calculate`,
    {
      method: 'POST',
      headers: {
        'Authorization': `${accessToken}`,
        'accept': '*/*'
      },
      credentials: 'include'
    }
  );

  if (!response.ok) {
    throw new Error('Could not update points');
  };
}

export const deleteMatch = async (matchId: number): Promise<void> => {
  const accessToken: string = getAccessToken();

  const response: Response = await fetch(
    `${API_HOST}/match?match_id=${matchId}`,
    {
      method: 'DELETE',
      headers: {
        'Authorization': `${accessToken}`,
        'accept': '*/*'
      },
      credentials: 'include'
    }
  );

  if (!response.ok) {
    throw new Error('Could not delete match');
  };
}

export const getAdminUsers = async (pageIndex: number, pageSize: number, search: string): Promise<AdminUsersApiResponse> => {
  const accessToken: string = getAccessToken();
  const offset: number = pageIndex * pageSize;
  const queryParamsString: string = new URLSearchParams({
    limit: String(pageSize),
    offset: String(offset),
    search
  }).toString();

  const response: Response = await fetch(
    `${API_HOST}/admin/users?${queryParamsString}`,
    {
      headers: {
        'Authorization': `${accessToken}`,
        'accept': 'application/json'
      },
      credentials: 'include'
    }
  );

  if (!response.ok) {
    throw new Error('Error fetching admin users');
  }

  const data: AdminUser[] = await response.json();
  return {
    data,
    hasMore: data.length >= pageSize,
    pageIndex
  }
}

export const updateAdminUserPassword = async (phoneNumber: string, newPassword: string): Promise<void> => {
  const accessToken: string = getAccessToken();
  const response: Response = await fetch(
    `${API_HOST}/admin/users/password`,
    {
      method: 'PUT',
      headers: {
        'Authorization': `${accessToken}`,
        'Content-Type': 'application/json',
        'accept': 'application/json'
      },
      body: JSON.stringify({
        phone_number: phoneNumber,
        new_password: newPassword
      }),
      credentials: 'include'
    }
  );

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
}

export const createAdminUser = async (payload: AdminCreateUserPayload): Promise<AdminUser> => {
  const accessToken: string = getAccessToken();
  const response: Response = await fetch(
    `${API_HOST}/admin/users`,
    {
      method: 'POST',
      headers: {
        'Authorization': `${accessToken}`,
        'Content-Type': 'application/json',
        'accept': 'application/json'
      },
      body: JSON.stringify(payload),
      credentials: 'include'
    }
  );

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
}

export const getWhatsAppAuthStatus = async (): Promise<WhatsAppAuthStatus> => {
  const accessToken: string = getAccessToken();
  const response: Response = await fetch(`${API_HOST}/admin/whatsapp/status`, {
    headers: {
      Authorization: `${accessToken}`,
      accept: 'application/json',
    },
    credentials: 'include',
  });

  if (!response.ok) {
    throw new Error('Unable to fetch WhatsApp auth status');
  }

  return response.json();
};

export const createWhatsAppPairCode = async (phoneNumber: string): Promise<WhatsAppPairCode> => {
  const accessToken: string = getAccessToken();
  const response: Response = await fetch(`${API_HOST}/admin/whatsapp/pair-code`, {
    method: 'POST',
    headers: {
      Authorization: `${accessToken}`,
      accept: 'application/json',
      'Content-Type': 'application/json',
    },
    body: JSON.stringify({ phone_number: phoneNumber }),
    credentials: 'include',
  });

  if (response.status === 400) {
    throw new Error('Please provide a valid international phone number');
  }
  if (response.status === 409) {
    throw new Error('WhatsApp is already authenticated');
  }
  if (response.status === 503) {
    throw new Error('WhatsApp is disabled on the API (WHATSAPP_ENABLED=false)');
  }
  if (response.status === 424) {
    let reason = '';
    try {
      const body = await response.json();
      reason = body?.reason ? ` (${body.reason})` : '';
    } catch {
      reason = '';
    }
    throw new Error(`WhatsApp pairing session is not ready yet${reason}`);
  }
  if (!response.ok) {
    let reason = '';
    try {
      const body = await response.json();
      reason = body?.reason ? ` (${body.reason})` : '';
    } catch {
      reason = '';
    }
    throw new Error(`Unable to create WhatsApp pairing code${reason}`);
  }

  return response.json();
};

export const resetWhatsAppAuth = async (): Promise<void> => {
  const accessToken: string = getAccessToken();
  const response: Response = await fetch(`${API_HOST}/admin/whatsapp/reset`, {
    method: 'POST',
    headers: {
      Authorization: `${accessToken}`,
      accept: 'application/json',
    },
    credentials: 'include',
  });

  if (response.status === 503) {
    throw new Error('WhatsApp is disabled on the API (WHATSAPP_ENABLED=false)');
  }
  if (!response.ok) {
    throw new Error('Unable to reset WhatsApp authentication');
  }
};
