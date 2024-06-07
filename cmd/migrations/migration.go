package main

import (
	goservice "github.com/leductoan3082004/go-sdk"
	"github.com/leductoan3082004/go-sdk/plugin/storage/sdkgorm"
	"gorm.io/gorm"
	"hareta/appCommon"
	blogtagmodel "hareta/modules/blog-tag/model"
	blogmodel "hareta/modules/blog/model"
	cartmodel "hareta/modules/cart/model"
	eventmodel "hareta/modules/event/model"
	eventitemmodel "hareta/modules/event_item/model"
	groupitemmodel "hareta/modules/group_item/model"
	itemmodel "hareta/modules/item/model"
	itemimagemodel "hareta/modules/item_image/model"
	itemordermodel "hareta/modules/item_order/model"
	ordermodel "hareta/modules/order/model"
	passwordrecoverymodel "hareta/modules/password_recovery/model"
	usermodel "hareta/modules/user/model"
	userlikeitemmodel "hareta/modules/user_like_item/model"
)

func main() {
	sc := goservice.New(
		goservice.WithName("hareta"),
		goservice.WithVersion("1.0.0"),
		goservice.WithInitRunnable(sdkgorm.NewGormDB("gorm", appCommon.PluginGorm)),
	)
	if err := sc.Init(); err != nil {
		panic(err)
	}

	db := sc.MustGet(appCommon.PluginGorm).(*gorm.DB)
	sc.Logger("migrations").Info("Migrating database")
	if err := db.AutoMigrate(
		&itemmodel.Item{},
		&itemimagemodel.ItemImage{},

		&ordermodel.Order{},
		&itemordermodel.ItemOrder{},
		&cartmodel.Cart{},
		&usermodel.User{},
		&passwordrecoverymodel.PasswordRecovery{},
		&userlikeitemmodel.UserLikeItem{},
		&groupitemmodel.GroupItem{},
		&eventmodel.Event{},
		&eventitemmodel.EventItem{},
		&blogmodel.Blog{},
		&blogtagmodel.BlogTag{},
	); err != nil {
		panic(err)
	}
}
