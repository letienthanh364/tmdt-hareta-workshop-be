package userbiz

import (
	"context"
	"demo/common"
	"demo/modules/user/usermodel"
)

type RegisterStorage interface {
	Find(ctx context.Context, conditions map[string]interface{}, moreInfo ...string) (*usermodel.UserModel, error)
	CreateUser(ctx context.Context, data *usermodel.UserModel) error
}

type Hasher interface {
	Hash(data string) string
}

type registerBusiness struct {
	registerStorage RegisterStorage
	hasher          Hasher
}

func NewRegisterBusiness(registerStorage RegisterStorage, hasher Hasher) *registerBusiness {
	return &registerBusiness{
		registerStorage: registerStorage,
		hasher:          hasher,
	}
}

func (business *registerBusiness) Register(ctx context.Context, data *usermodel.UserModel) error {

	user, _ := business.registerStorage.Find(ctx, map[string]interface{}{"email": data.Email})

	if user != nil {
		return usermodel.ErrEmailExisted
	}
	user, _ = business.registerStorage.Find(ctx, map[string]interface{}{"username": data.Username})
	if user != nil {
		return usermodel.ErrUsernameExisted
	}

	salt := common.GenSalt(50)

	data.Password = business.hasher.Hash(data.Password + salt)
	data.Salt = salt
	data.Role = "user" // hard code
	data.Status = 1

	if err := business.registerStorage.CreateUser(ctx, data); err != nil {
		return common.ErrCannotCreateEntity(usermodel.EntityName, err)
	}

	return nil
}
