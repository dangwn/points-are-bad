package schema

// PredictionCutoffConfig holds the prediction lock configuration.
type PredictionCutoffConfig struct {
	PredictionCutoffHoursBefore int  `json:"prediction_cutoff_hours_before"`
	AcceptNewUsers              bool `json:"accept_new_users"`
}

// AcceptNewUsersConfig holds the new user acceptance toggle.
type AcceptNewUsersConfig struct {
	AcceptNewUsers bool `json:"accept_new_users"`
}
