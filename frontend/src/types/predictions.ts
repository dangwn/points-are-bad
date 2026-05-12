export type UserPrediction = {
  prediction_id: string;
  home_goals: number | null;
  away_goals: number | null;
  match: {
    match_datetime_utc: string;
    match_day: number;
    home: string;
    away: string;
    home_goals: number | null;
    away_goals: number | null;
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
};

export type UserPredictionsByMatchDay = {
  completed_predictions: UserPrediction[];
  upcoming_predictions: UserPrediction[];
};
