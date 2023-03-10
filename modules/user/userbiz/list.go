package userbiz

import (
	"context"
	"demo/common"
	"demo/modules/user/usermodel"
)

type ListStore interface {
	List(ctx context.Context, conditions map[string]interface{}, paging *common.Paging) ([]usermodel.UserModel, error)
}

type ListBiz struct {
	store ListStore
}

func NewLIstBiz(store ListStore) *ListBiz {
	return &ListBiz{store: store}
}

func (s *ListBiz) ListUser(ctx context.Context, paging *common.Paging) ([]usermodel.UserModel, error) {
	users, err := s.store.List(ctx, nil, paging)
	if err != nil {
		return nil, err
	}
	for i := range users {
		users[i].Mask(false)
	}
	return users, err
}
