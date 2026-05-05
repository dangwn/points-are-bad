export const CLIENT_HOST: string =
  process.env.NEXT_PUBLIC_CLIENT_HOST || 'https://points-are-bad.com';
export const API_HOST: string =
  process.env.NEXT_PUBLIC_API_HOST || 'https://api.points-are-bad.com';
export const NULL_PREDICTION_PENALTY: number = parseInt(
  process.env.NEXT_PUBLIC_NULL_PREDICTION_PENALTY || '10',
  10
);
export const PREDICTION_CUTOFF_TIMESTAMP_UTC: string =
  process.env.NEXT_PUBLIC_PREDICTION_CUTOFF_TIMESTAMP_UTC || '12:00 AM UTC';

export const QUERY_OPTIONS = {
  refetchOnWindowFocus: false
}

console.log(CLIENT_HOST, API_HOST)
