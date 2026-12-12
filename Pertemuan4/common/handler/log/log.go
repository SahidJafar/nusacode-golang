package log

import "github.com/sirupsen/logrus"

func init() {
	logrus.SetFormatter(&logrus.TextFormatter{
		FullTimestamp: true,
		DisableQuote:  true,
	})
}

// Logrus mencetak log sesuai level: debug, info, warning, error, fatal, panic.
func Logrus(logType, message string) {
	switch logType {
	case "debug":
		logrus.Debug(message)
	case "warning":
		logrus.Warning(message)
	case "error":
		logrus.Error(message)
	case "fatal":
		logrus.Fatal(message)
	case "panic":
		logrus.Panic(message)
	default:
		logrus.Info(message)
	}
}
