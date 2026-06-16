export type UserPrediction = {
  prediction_id: string;
  home_goals: number | null;
  away_goals: number | null;
  penalties: boolean | null;
  match: {
    match_id: string;
    match_datetime_utc: string;
    match_day: number;
    home: string;
    away: string;
    can_have_penalties: boolean;
    home_goals: number | null;
    away_goals: number | null;
    penalties: boolean | null;
  };
  user: {
    username: string;
    is_admin: boolean;
  };
};

export type NewPrediction = {
  prediction_id: string;
  home_goals: number | null;
  away_goals: number | null;
  penalties: boolean | null;
};

export type UserPredictionsByMatchDay = {
  completed_predictions: UserPrediction[];
  upcoming_predictions: UserPrediction[];
};

export type PredictionMatrixCell = {
  home_goals: number;
  away_goals: number;
  prediction_count: number;
  prediction_percentage: number;
};

export type MatchPredictionMatrix = {
  match_id: string;
  match_datetime_utc: string;
  home: string;
  away: string;
  total_predictions: number;
  matrix: PredictionMatrixCell[];
};
