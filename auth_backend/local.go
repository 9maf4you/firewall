package auth

import (
	"errors"

	"github.com/9maf4you/firewall/databases"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

var (
	db = databases.DB
)

func init() {
	db.AutoMigrate(&User{})
}

type User struct {
	gorm.Model
	Name     string `gorm:"index:idx_name,unique"`
	Password []byte
}

func (u *User) Add() error {
	u.Password, _ = bcrypt.GenerateFromPassword(u.Password, bcrypt.DefaultCost)
	return db.Create(&u).Error
}

func (u *User) CheckPassword(password []byte) error {
	res := db.First(&u)
	if res.RowsAffected == 0 {
		return errors.New("User not found")
	}
	//fmt.Println("fromdb", u.Password)
	//fmt.Println("passed", password)

	err := bcrypt.CompareHashAndPassword(u.Password, password)
	if err != nil {
		return err
	} else {
		return nil
	}
}
