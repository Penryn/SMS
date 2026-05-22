package svc

import (
	"StudentManagement/internal/config"
	"fmt"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"log"
)

type ServiceContext struct {
	Config config.Config
	DBConn *gorm.DB
}

func NewServiceContext(c config.Config) *ServiceContext {
	dsn := fmt.Sprintf(c.GaussConf.DSN, c.GaussConf.Host, c.GaussConf.User, c.GaussConf.Pass, c.GaussConf.DBName, c.GaussConf.Port)
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal(fmt.Sprintf("failed to connect to database: %v", err))
	}
	return &ServiceContext{
		Config: c,
		DBConn: db,
	}
}
