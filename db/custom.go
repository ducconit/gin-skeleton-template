package db

import "gorm.io/gorm"

func Raw(sql string, values ...any) *gorm.DB {
	return Q.db.Raw(sql, values...)
}

func DB() *gorm.DB {
	return Q.db
}
