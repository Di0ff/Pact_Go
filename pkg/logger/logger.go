package logger

import (
	"log"

	"go.uber.org/zap"
)

var Zap *zap.Logger

func Run() {
	var err error
	Zap, err = zap.NewProduction()
	if err != nil {
		log.Fatal(err)
	}
}
