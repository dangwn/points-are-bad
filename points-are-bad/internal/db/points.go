package db

import (
	"context"
	"time"

	s "github.com/dangwn/points-are-bad/points-are-bad/internal/db/schema"
)

// GetPointsByUserID returns the score for a single user.
func (d *Driver) GetPointsByUserID(ctx context.Context, id string) (*s.Score, error) {
	var points s.Score
	result := d.db.WithContext(ctx).Model(userModel).Where("user_id = ?", id).First(&points)
	return &points, result.Error
}

// GetLeaderboard returns a paginated leaderboard sorted by position.
func (d *Driver) GetLeaderboard(ctx context.Context, limit, offset int) ([]s.LeaderboardUser, error) {
	var leaderboard []s.LeaderboardUser
	result := d.db.WithContext(ctx).Model(userModel).Order("position").Order("username").Limit(limit).Offset(offset).Find(&leaderboard)
	return leaderboard, result.Error
}

// UpdatePoints recalculates and stores points for all users.
func (d *Driver) UpdatePoints(ctx context.Context, nullPredictionsPenalty int) error {
	nowUTC := time.Now().UTC()
	todayStartUTC := time.Date(nowUTC.Year(), nowUTC.Month(), nowUTC.Day(), 0, 0, 0, 0, time.UTC)
	nextDayStartUTC := todayStartUTC.AddDate(0, 0, 1)

	query := `UPDATE users
        SET points = new_points.points, correct_scores = new_points.correct_scores, largest_error = new_points.largest_error, position = new_points.position
        FROM (
                SELECT *, RANK() OVER (ORDER BY points ASC, correct_scores DESC, largest_error ASC) as position
                FROM (
                    SELECT user_id, SUM(points) as points, COUNT(CASE WHEN points = 0 THEN 1 END) as correct_scores, MAX(points) as largest_error
                    FROM (
                        SELECT user_id,
                            CASE
                                WHEN pred_hg IS NULL OR pred_ag IS NULL THEN ?
                                WHEN can_have_penalties AND penalties IS NOT NULL AND (pred_penalties IS NULL OR pred_penalties != penalties)
                                    THEN ABS(pred_hg - hg) + ABS(pred_ag - ag) + 1
                                ELSE ABS(pred_hg - hg) + ABS(pred_ag - ag)
                            END as points
                        FROM (
                            SELECT user_id, pred_hg, pred_ag, pred_penalties, home_goals as hg, away_goals as ag, can_have_penalties, penalties
                            FROM (
                                SELECT user_id, home_goals as pred_hg, away_goals as pred_ag, penalties as pred_penalties, match_id
                                FROM predictions
                            ) as t1
                            JOIN matches on t1.match_id = matches.match_id
                            WHERE
                            matches.match_datetime_utc < ? AND
                            matches.home_goals IS NOT NULL AND
                            matches.away_goals IS NOT NULL
                        ) as t2
                    ) as t3
                    GROUP BY user_id
                ) as t4
        ) as new_points
        WHERE users.user_id = new_points.user_id`

	return d.db.WithContext(ctx).Exec(query, nullPredictionsPenalty, nextDayStartUTC).Error
}
