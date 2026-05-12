export type MatchWithoutGoals = {
  match_datetime_utc: string;
  match_day: number;
  home: string;
  away: string;
};

export type MatchDaySelection = {
  current_match_day: number | null;
  next_match_day: number | null;
  selected_match_day: number | null;
};

export type Match = MatchWithoutGoals & {
  home_goals: number | null;
  away_goals: number | null;
};

export type MatchWithId = Match & {
  match_id: string;
};
