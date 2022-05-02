package entity

import (
	"testing"

	"project/pkg/random"

	"gorm.io/gorm"
)

func FuzzAdminUser_CheckPassword(f *testing.F) {
	text := []string{"123456", random.Strings(10)}
	for _, v := range text {
		f.Add(v)
	}
	f.Fuzz(func(t *testing.T, pwd string) {
		au := &AdminUser{Password: pwd}
		_ = au.BeforeSave(&gorm.DB{})
		if au.CheckPassword(pwd) {
			t.Logf("[pass] input:%v, store:%v", pwd, au.Password)
		} else {
			t.Errorf("[fail] input:%v, store:%v", pwd, au.Password)
		}
	})
}
