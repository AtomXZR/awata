package database

import (
	"gorm.io/gorm"
)

//
//
//

type Avatar struct {
	gorm.Model

	Email string `gorm:"size:320;uniqueIndex;not null"`

	//

	EmailMD5    string `gorm:"size:32;uniqueIndex;not null"`
	EmailSHA256 string `gorm:"size:64;uniqueIndex;not null"`
}

//
//
//

func migrate(connx *gorm.DB) error {
	if err := connx.AutoMigrate(&Avatar{}); err != nil {
		return err
	}

	//

	return nil
}
