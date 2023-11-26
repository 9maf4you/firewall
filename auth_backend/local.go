package auth

import (
	"errors"

	"github.com/9maf4you/firewall/databases"
	"github.com/sirupsen/logrus"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

var (
	db = databases.PGDB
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
	err := db.Create(&u).Error
	if err != nil {
		logrus.Errorf("A new user %s could not be created", u.Name)
		return err
	} else {
		logrus.Infof("A new user %s has been added", u.Name)
		return nil
	}
}

func (u *User) CheckPassword() error {
	sentPasswd := u.Password
	res := db.First(&u)
	if res.RowsAffected == 0 {
		return errors.New("User not found")
	}

	err := bcrypt.CompareHashAndPassword(u.Password, sentPasswd)
	if err != nil {
		logrus.Warnf("Passwords for %s didn't matched: %s", u.Name, err)
		return err
	} else {
		return nil
	}
}

func init() {
	u := User{Name: "user1", Password: []byte("password")}
	u.Add()
}
