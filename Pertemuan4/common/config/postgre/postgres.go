package postgre

import (
	"fmt"
	"time"

	"tugas4/common/handler/log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"gorm.io/gorm/schema"
)

type Postgre struct{}

var ClientPostgre *gorm.DB

func (Postgre) Connect(dbUrl string) {
	log.Logrus("info", "🚀 starting load connection postgres")

	db, err := gorm.Open(postgres.Open(dbUrl), &gorm.Config{
		NamingStrategy: schema.NamingStrategy{
			SingularTable: true,
		},
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		log.Logrus("error", "   ❌ error postgres connection")
		panic(fmt.Errorf("postgres connection failed: %w", err))
	}

	sqlDB, err := db.DB()
	if err != nil {
		log.Logrus("error", "   ❌ error postgres connection")
		panic(err)
	}

	sqlDB.SetConnMaxIdleTime(time.Hour)
	sqlDB.SetConnMaxLifetime(5 * time.Minute)
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)

	if err := sqlDB.Ping(); err != nil {
		log.Logrus("error", "   ❌ postgres ping failed")
		panic(fmt.Errorf("postgres ping failed: %w", err))
	}

	ClientPostgre = db

	log.Logrus("info", "✅ finish load connection postgres")
}

// Migrate membuat / menyesuaikan tabel sesuai model GORM.
func (Postgre) Migrate(models ...any) {
	log.Logrus("info", "🚀 starting auto migrate postgres")

	if err := ClientPostgre.AutoMigrate(models...); err != nil {
		log.Logrus("error", "   ❌ auto migrate failed")
		panic(err)
	}

	log.Logrus("info", "✅ finish auto migrate postgres")
}

func (Postgre) Close() {
	log.Logrus("info", "🚀 close postgres connection")

	if ClientPostgre == nil {
		return
	}

	db, err := ClientPostgre.DB()
	if err != nil {
		log.Logrus("error", fmt.Sprintf("   🛑 postgres disconnected error : %v", err))
		return
	}
	db.Close()

	log.Logrus("info", "✅ finish close postgres connection")
}
