package permission

import (
	"github.com/casbin/casbin/v2"
	gormadapter "github.com/casbin/gorm-adapter/v3"
	"github.com/sirupsen/logrus"
)

var (
	CE *casbin.Enforcer
)

type CasbinRule struct {
	ID    uint   `gorm:"primaryKey;autoIncrement"`
	Ptype string `gorm:"size:100"`
	V0    string `gorm:"size:100"`
	V1    string `gorm:"size:100"`
	V2    string `gorm:"size:100"`
	V3    string `gorm:"size:100"`
	V4    string `gorm:"size:100"`
	V5    string `gorm:"size:100"`
}

func ReadPolicy(sub string, obj string, act string) bool {
	err := CE.LoadPolicy()
	if err != nil {
		logrus.Error("LoadPolicy failed, err: ", err)
		return false
	}
	if err != nil {
		logrus.Error(err)
		return false
	} else {
		ok, err := CE.Enforce(sub, obj, act)

		if err != nil {
			logrus.Error(err)
			return false
		}

		if ok {
			logrus.Infof("%s is Allowed for to %s with %s", sub, act, obj)
			return true
		} else {
			logrus.Warnf("%s is Forbiden to %s with %s", sub, act, obj)
			return false
		}
	}
}

func SaveUserGroup(username string, group string) {
	val, err := CE.AddNamedGroupingPolicy("g", username, group)
	if err != nil {
		logrus.Error(err)
	} else {
		logrus.Info(val)
	}
	CE.SavePolicy()
}

func SaveResourceGroup(resource string, resourcegroup string) {
	//val, err := CE.AddGroupingPolicy(resource, resourcegroup)
	val, err := CE.AddNamedGroupingPolicy("g2", resource, resourcegroup)
	if err != nil {
		logrus.Error(err)
	} else {
		logrus.Info(val)
	}
	CE.SavePolicy()
}

func SavePolicy(subject string, object string, action string) {
	val, err := CE.AddPolicy(subject, object, action)
	if err != nil {
		logrus.Error(err)
	} else {
		logrus.Info(val)
	}
	CE.SavePolicy()
}

func init() {
	a, err := gormadapter.NewAdapter("sqlite3", "test.db") // Your driver and data source.
	if err != nil {
		logrus.Error(err)
	}
	e, err := casbin.NewEnforcer("./permission/model.conf", a)
	if err != nil {
		panic(err)
	}

	CE = e

}
