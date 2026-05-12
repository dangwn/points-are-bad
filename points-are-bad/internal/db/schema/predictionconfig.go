package schema

// PredictionCutoffConfig holds the daily UTC cutoff used to lock predictions.
type PredictionCutoffConfig struct {
	PredictionCutoffTimeUTC string `json:"prediction_cutoff_time_utc"`
}
