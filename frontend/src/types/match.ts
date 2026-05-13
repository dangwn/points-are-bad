export type MatchWithoutGoals = {
  match_datetime_utc: string;
  match_day: number;
  home: string;
  away: string;
  can_have_penalties: boolean;
};

export type MatchDaySelection = {
  current_match_day: number | null;
  next_match_day: number | null;
  selected_match_day: number | null;
};

export type AllMatchDays = {
  complete_matchdays: number[];
  upcoming_matchdays: number[];
};

export type MatchDayMatches = {
  completed_matches: MatchWithoutGoals[];
  upcoming_matches: MatchWithoutGoals[];
};

export type Match = MatchWithoutGoals & {
  home_goals: number | null;
  away_goals: number | null;
  penalties: boolean | null;
};

export type MatchWithId = Match & {
  match_id: string;
};
