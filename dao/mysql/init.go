package mysql

import (
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var dsn = "cost:Qyf2PyAEwrCzBtED@tcp(192.168.1.42:3306)/cost?charset=utf8&parseTime=True&loc=Local"

var db *gorm.DB

func GetClient() *gorm.DB {
	if db == nil {
		Init()
	}
	return db
}

func Init() {
	var err error
	db, err = gorm.Open(mysql.Open(dsn), &gorm.Config{
		SkipDefaultTransaction: true,
		PrepareStmt:            true,
		Logger:                 logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		panic(err)
	}
}
