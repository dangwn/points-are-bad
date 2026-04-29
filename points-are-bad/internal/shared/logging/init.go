package logging

import "log"

func init() {
	log.SetFlags(log.Flags() &^ (log.Ldate | log.Ltime))
}
