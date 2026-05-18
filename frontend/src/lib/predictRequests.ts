import type { PredictRequestPayload, PredictResponse, PredictStatus } from '@/types/predict';
import { getAccessToken } from './accessToken';
import { PREDICT_API_HOST } from './constants';

const buildAuthHeaders = (): HeadersInit => {
  return {
    Authorization: `${getAccessToken()}`,
    'Content-Type': 'application/json',
    accept: 'application/json',
  };
};

const parseError = async (response: Response, fallback: string): Promise<string> => {
  try {
    const payload = await response.json();
    if (typeof payload?.detail === 'string') {
      return payload.detail;
    }
  } catch {
    // ignore parse errors and use fallback
  }

  if (response.status === 401) {
    return 'Admin access required';
  }

  return fallback;
};

export const getPredictStatus = async (): Promise<PredictStatus> => {
  const response: Response = await fetch(`${PREDICT_API_HOST}/predict/status`, {
    headers: buildAuthHeaders(),
    credentials: 'include',
  });

  if (!response.ok) {
    throw new Error(await parseError(response, 'Could not load predictor status'));
  }

  return response.json();
};

export const refreshPredictor = async (): Promise<PredictStatus> => {
  const response: Response = await fetch(`${PREDICT_API_HOST}/predict/refresh`, {
    method: 'POST',
    headers: buildAuthHeaders(),
    credentials: 'include',
  });

  if (!response.ok) {
    throw new Error(await parseError(response, 'Could not refresh predictor'));
  }

  return response.json();
};

export const requestPrediction = async (
  payload: PredictRequestPayload
): Promise<PredictResponse> => {
  const response: Response = await fetch(`${PREDICT_API_HOST}/predict`, {
    method: 'POST',
    headers: buildAuthHeaders(),
    body: JSON.stringify(payload),
    credentials: 'include',
  });

  if (!response.ok) {
    throw new Error(await parseError(response, 'Could not generate prediction'));
  }

  return response.json();
};
