package email

func createEmailBody(token string) string {
	return emailBase + signupTokenURL + token
}

func createEmailHTML(token string) string {
	return "<p>" + emailBase + "<a href=\"" + signupTokenURL + token + "\">" + "Verify Email</a></p>"
}
