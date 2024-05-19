package blogusecase

import (
	"context"
	"github.com/leductoan3082004/go-sdk/logger"
	"hareta/appCommon"
	blogmodel "hareta/modules/blog/model"
)

type BlogListDTO struct {
	Title *string `json:"title" form:"title"`
}

type blogListRepo interface {
	List(
		ctx context.Context,
		paging *appCommon.Paging,
		filter *BlogListDTO,
		ids []int64,
		moreInfo ...string,
	) ([]blogmodel.Blog, error)
}

type blogListUseCase interface {
	List(ctx context.Context, paging *appCommon.Paging, filter *BlogListDTO) ([]blogmodel.Blog, error)
}

type blogListUsecase struct {
	repo   blogListRepo
	logger logger.Logger
}

func NewBlogListUseCase(repo blogListRepo) blogListUseCase {
	return &blogListUsecase{
		repo:   repo,
		logger: logger.GetCurrent().GetLogger("BlogListUseCase"),
	}
}

func (biz *blogListUsecase) List(ctx context.Context, paging *appCommon.Paging, filter *BlogListDTO) ([]blogmodel.Blog, error) {
	paging.Fulfill()
	result, err := biz.repo.List(ctx, paging, filter, nil, "Tags")
	if err != nil {
		biz.logger.WithSrc().Errorln(err)
		return []blogmodel.Blog{}, appCommon.ErrCannotListEntity(blogmodel.EntityName, err)
	}
	if result != nil && len(result) > 0 {
		paging.NextCursor = result[len(result)-1].FakeId
	}
	return result, nil
}
