package email

import c "github.com/dangwn/points-are-bad/points-are-bad/config"

func createEmailBody(token string) string {
	return c.EmailBase + c.SignupTokenURL + token
}

func createEmailHTML(token string) string {
	return "<p>" + c.EmailBase + "<a href=\"" + c.SignupTokenURL + token + "\">" + "Verify Email</a></p>"
}
