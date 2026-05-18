export type PredictStatus = {
  ready: boolean;
  team_count: number;
  team_names: string[];
  last_checked_at: string | null;
  last_refreshed_at: string | null;
  last_refresh_reason: 'startup' | 'manual' | 'poll' | null;
  last_error: string | null;
};

export type PredictRequestPayload = {
  home_team: string;
  away_team: string;
  n_sims: number;
  use_best_ev: boolean;
};

export type PredictResponse = {
  home_team: string;
  away_team: string;
  home_score: number;
  away_score: number;
};
