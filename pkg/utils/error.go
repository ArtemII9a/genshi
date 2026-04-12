package utils

import "log"

func HandleFatal(msg string, err error) {
	if err != nil {
		log.Fatal(msg, err)
	}
}
