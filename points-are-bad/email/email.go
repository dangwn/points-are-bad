package email

func createEmailBody(token string) string {
	return EMAIL_BASE + SIGNUP_TOKEN_URL + token
}

func createEmailHtml(token string) string {
	return "<p>" + EMAIL_BASE + "<a href=\"" + SIGNUP_TOKEN_URL + token + "\">" + "Verify Email</a></p>"
}
