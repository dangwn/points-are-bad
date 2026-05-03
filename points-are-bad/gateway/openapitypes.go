package gateway

// DisplayUserResponse is the response payload for the current user endpoint.
type DisplayUserResponse struct {
	Username string `json:"username"`
	IsAdmin  bool   `json:"is_admin"`
}
