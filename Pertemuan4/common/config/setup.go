package config

import (
	"tugas4/common/config/postgre"
	"tugas4/common/config/redis"
	"tugas4/common/handler/log"
	"tugas4/internal/model/postgres"

	"github.com/spf13/viper"
)

// Environment membaca file environment/config.json.
func Environment() {
	log.Logrus("info", "🚀 starting load environment")

	viper.SetConfigName("config")
	viper.SetConfigType("json")
	viper.AddConfigPath("environment")

	if err := viper.ReadInConfig(); err != nil {
		log.Logrus("error", "   ❌ error load config")
		panic(err)
	}

	log.Logrus("info", "✅ finish load environment")
}

// SetupOpen membuka koneksi yang dibutuhkan aplikasi.
func SetupOpen(connection []string) {
	for _, ls := range connection {
		switch ls {
		case "postgres":
			postgre.Postgre{}.Connect(viper.GetString("database.postgre.url"))
			if viper.GetBool("database.postgre.auto_migrate") {
				postgre.Postgre{}.Migrate(&postgres.Profile{})
			}
		case "redis":
			if !viper.GetBool("redis.enabled") {
				log.Logrus("info", "⏭️  redis disabled, skip connection")
				continue
			}
			redis.Redis{}.Connect(viper.GetString("redis.host"), viper.GetString("redis.password"), viper.GetInt("redis.db"))
		}
	}
}

// SetupClose menutup koneksi saat aplikasi berhenti.
func SetupClose(connection []string) {
	for _, ls := range connection {
		switch ls {
		case "postgres":
			postgre.Postgre{}.Close()
		case "redis":
			redis.Redis{}.Close()
		}
	}
}
