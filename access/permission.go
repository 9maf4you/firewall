package permission

import (
	"github.com/casbin/casbin/v2"
	gormadapter "github.com/casbin/gorm-adapter/v3"
	"github.com/sirupsen/logrus"
)

var (
	CE *casbin.Enforcer
)

type Policy struct {
	Subject string `validate:"required" json:"subject"` // Username
	Object  string `validate:"required" json:"object"`  // Resouce
	Action  string `validate:"required" json:"action"`  // Action: CRUD
}

type ResourceGroup struct {
	Resource string `validate:"required" json:"resource"` // Username
	Group    string `validate:"required" json:"group"`    // Resouce
}

type Role struct {
	User string `validate:"required" json:"user"` // Username
	Role string `validate:"required" json:"role"` // Resouce
}

func ReadPolicy(sub string, obj string, act string) bool {
	err := CE.LoadPolicy()
	if err != nil {
		logrus.Error("LoadPolicy failed, err: ", err)
		return false
	} else {
		ok, err := CE.Enforce(sub, obj, act)

		if ok {
			logrus.Infof("%s is Allowed to %s with %s", sub, act, obj)
			return true
		} else {
			logrus.Warnf("%s is Forbiden to %s with %s. %s", sub, act, obj, err)
			return false
		}
	}
}

// Adds user to a user-group
func AddUser2Role(username string, role string) error {
	val, err := CE.AddNamedGroupingPolicy("g", username, role)
	if err != nil {
		logrus.Error(err)
	} else {
		logrus.Info(val)
	}
	return CE.SavePolicy()
}

// Adds resource to a resource group
func AddResource2group(resource string, resourcegroup string) error {
	//val, err := CE.AddGroupingPolicy(resource, resourcegroup)
	val, err := CE.AddNamedGroupingPolicy("g2", resource, resourcegroup)
	if err != nil {
		logrus.Error(err)
	} else {
		logrus.Info(val)
	}
	return CE.SavePolicy()
}

// Adds a new policy
// Who ( subject - user or group )
// Which ( object - resource )
// What can do ( action CRUD)
func AddPolicy(subject string, object string, action string) error {
	val, err := CE.AddPolicy(subject, object, action)
	if err != nil {
		logrus.Error(err)
	} else {
		logrus.Info(val)
	}
	return CE.SavePolicy()
}

func UpdatePolicy() error {
	val, err := CE.UpdatePolicy([]string{"usergroup1", "dst1", "read"}, []string{"usergroup1", "dst1", "delete"})
	if err != nil {
		logrus.Error(err)
	} else {
		logrus.Info(val)
	}
	return CE.SavePolicy()
}

func init() {
	a, err := gormadapter.NewAdapter("sqlite3", "test.db") // Your driver and data source.
	if err != nil {
		logrus.Error(err)
	}
	e, err := casbin.NewEnforcer("./access/model.conf", a)
	if err != nil {
		logrus.Error(err)
		panic(err)
	}

	CE = e

}
