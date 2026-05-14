package schema

// PredictionCutoffConfig holds the prediction lock configuration.
type PredictionCutoffConfig struct {
	PredictionCutoffHoursBefore int `json:"prediction_cutoff_hours_before"`
}
