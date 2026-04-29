export const CLIENT_HOST: string = process.env.CLIENT_HOST || 'https://points-are-bad.com';
export const API_HOST: string = process.env.API_HOST || 'https://api.points-are-bad.com';
export const NULL_PREDICTION_PENALTY: number = parseInt(process.env.NULL_PREDICTION_PENALTY || '10');

export const QUERY_OPTIONS = {
  refetchOnWindowFocus: false
}
