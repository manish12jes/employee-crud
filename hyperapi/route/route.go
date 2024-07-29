package route

import (
	"github.com/labstack/echo"
	em "github.com/labstack/echo/middleware"
	"github.com/mataharimall/hyperapi/component"
	"github.com/mataharimall/hyperapi/controller"
	"github.com/mataharimall/hyperapi/route/middleware"
	config "github.com/spf13/viper"
)

// Init is a function to initialize the application.
func Init() {
	// call logger as initialized system
	component.InitLogger()

	e := echo.New()
	//this end-point should be return content type text/html, don't put under Bind
	e.GET("/auth/deeplink/forget_password", controller.DeepLinkForgetPassword)
	e.GET("/deeplink/:link_type", controller.GetDeepLink)
	//static page
	pages := e.Group("/pages")
	pages.GET("/help/:pages_type", controller.StaticPages)
	pages.GET("/:id", controller.StaticPageV2)
	pages.GET("/payment/instruction/:so_number", controller.GetInstructionPages)
	pages.GET("/payment/thankyou/:so_number", controller.GetThankyouPages)

	// use AppBinder to check content type header from each request
	// use logger to log the request
	e.Use(middleware.Bind)
	e.Use(em.Logger())
	e.Use(middleware.MetadataMiddleware, middleware.JWTAuth)
	e.Use(em.Recover())
	e.Use(em.BodyDumpWithConfig(em.BodyDumpConfig{
		Skipper: middleware.BodyDumpSkipper,
		Handler: middleware.BodyDumpHandler,
	}))
	e.Use(middleware.CheckMaintenanceMode)
	// getting authentication for all login method
	e.POST("/auth/:auth_type", controller.Auth)
	e.POST("/verifyotp", controller.Verify)

	e.GET("/init", controller.AppInit)
	e.GET("/localization/glossary", controller.AppGlossary)

	e.GET("/seeheaders", controller.SeeHeaders)
	// end-point group auth
	me := e.Group("/me")
	// get and update profile detail
	me.GET("", controller.ProfileMe)
	me.PUT("/edit", controller.ProfileUpdate)
	me.GET("/notifications", controller.UserNotifications)

	// end-point group address of any user
	me.GET("/addresses", controller.GetAllAddresses)
	me.POST("/addresses", controller.Address)
	me.PUT("/addresses/:address_id", controller.Address)
	me.DELETE("/addresses/:address_id", controller.Address)
	me.DELETE("/cards/:card_id", controller.DeleteCard)

	// end-point group categories
	category := e.Group("/categories")
	category.POST("/store/:store_id/product/:parent_category_id", controller.Search)
	category.GET("/store/:store_id", controller.GetCategoryByStoreID)
	category.POST("/store/:store_id/banner/:banner_id", controller.GetProductsByBannerID)

	// end-point group products
	products := e.Group("/products")
	products.GET("/upc/:upc/:store_id", controller.GetProductByUPC)
	products.GET("/id/:id", controller.GetProductByID)
	products.POST("/search/:store_id", controller.Search)
	products.GET("/recommendation/:id", controller.GetRelatedProducts)
	products.POST("/flashsale/:id/store/:store_id", controller.GetFlashSaleProducts)
	products.POST("/topsale/store/:store_id", controller.GetTopSaleProducts)
	products.POST("/vendor/:vendor_id/store/:store_id", controller.GetVendorProducts)
	products.POST("/dailyrecommendation/store/:store_id", controller.GetDailyRecommendedProducts)
	products.GET("/recently_viewed/:store_id", controller.RecentlyViewProducts)

	// end-point group stores
	stores := e.Group("/stores")
	stores.GET("/homepage", controller.GetStoreHomePage)
	stores.GET("/search", controller.GetAllStores)
	// stores.GET("/area/:delivery_type", controller.GetServiceAreas)
	// stores.GET("/address", controller.GetAddressLocation)

	// end-point group shoppinglist
	shoppinglist := e.Group("/shoppinglist")
	shoppinglist.POST("", controller.ShoppinglistCreate)
	shoppinglist.PUT("/:shoppinglist_id", controller.ShoppinglistUpdate)
	shoppinglist.GET("/detail/:shoppinglist_id", controller.ShoppinglistGetDetail)
	shoppinglist.GET("/my/:store_id", controller.ShoppinglistGet)
	shoppinglist.POST("/add", controller.ShoppinglistAddProduct)
	shoppinglist.DELETE("/remove/:shoppinglist_id/:product_id", controller.ShoppinglistDeleteProduct)
	shoppinglist.DELETE("/remove/:shoppinglist_id", controller.ShoppinglistDelete)

	// end-point group cart
	cart := e.Group("/cart")
	// cart.POST("/product/add/:store_id", controller.CartAddProduct)
	cart.POST("/product/update/:store_id", controller.CartAddProduct)
	cart.DELETE("/product/delete/:store_id/:product_id", controller.CartDeleteProduct)
	cart.POST("/shoppinglist/add/:store_id", controller.CartAddShoppingList)
	cart.GET("/store/active", controller.CartActiveStore)
	cart.GET("/store/get/:store_id", controller.CartGetDetailByStoreID)
	cart.DELETE("/store/delete/:store_id", controller.CartDeleteByStoreID)
	cart.POST("/orders/add/:store_id", controller.CartAddBySoNumber)
	cart.PUT("/:store_id", controller.CartUpdateCheckout)

	// end-point group checkout
	checkout := e.Group("/checkout")
	// checkout.GET("/paymentmethods/:store_id/:delivery_time_id/:delivery_type", controller.GetAvailablePaymentMethods)
	checkout.GET("/paymentmethods/:store_id/:delivery_service_id", controller.GetPaymentMethods)
	checkout.GET("/review/:store_id", controller.GetReview)
	checkout.POST("/order/:store_id", controller.CreateRequestOrder)
	checkout.GET("/check/:store_id", controller.CheckTimeCheckout)

	// end-point for payment
	payment := e.Group("/payment")
	payment.POST("/notification/vt", controller.VeritransNotification)         // this path has some exception in middleware to prevent errors related to missing headers
	payment.POST("/charge/creditcardvt/:store_id", controller.VeritransCharge) // this path has some exception in middleware to prevent errors related to missing headers
	payment.POST("/notification/doku", controller.DokuNotification)
	payment.POST("/doku/init/:store_id", controller.DokuInit)
	payment.POST("/doku/charge/:store_id", controller.DokuCharge)
	payment.POST("/applybin/:store_id", controller.ApplyBin)
	payment.POST("/applyovo/:store_id", controller.ApplyOvo)
	payment.POST("/charge/ovo/:store_id", controller.OvoCharge)
	payment.GET("/status/:so_number", controller.GetPaymentStatus)
	payment.POST("/cancellation", controller.PaymentCancellation)
	payment.POST("/nobuqr/init/:store_id", controller.NobuQRInit)
	payment.POST("/nobuqr/cancellation", controller.NobuQRCancellation)
	payment.POST("/nobuqr/charge/:store_id", controller.NobuQRCharge)
	payment.GET("/nobuqr/status/:so_number", controller.GetNobuPaymentStatus)
	payment.POST("/notification/nobuqr", controller.NobuQRNotification)
	payment.POST("/midtrans/init/:store_id", controller.MidtransInit)
	payment.POST("/midtrans/charge/:store_id", controller.MidtransCharge)
	payment.POST("/notification/midtrans", controller.MidtransNotification)
	payment.GET("/midtrans/status/:so_number", controller.GetMidtransPaymentStatus)
	payment.POST("/shopeepay/init/:store_id", controller.ShopeePayInit)
	payment.POST("/shopeepay/charge/:store_id", controller.ShopeePayCharge)
	payment.GET("/shopeepay/status/:so_number", controller.GetShopeePayPaymentStatus)
	payment.POST("/notification/shopeepay", controller.ShopeepayNotification)
	payment.POST("/bca-va/init/:store_id", controller.BCAVAInit)
	payment.POST("/bca-va/charge/:store_id", controller.BCAVACharge)
	payment.GET("/bca-va/status/:virtual_account", controller.GetBCAPaymentStatus)
	payment.POST("/bca-va/v1.0/access-token/b2b", controller.BCAAccessToken)
	payment.POST("/bca-va/v1.0/transfer-va/payment", controller.BCANotification)
	payment.POST("/bca-va/v1.0/transfer-va/inquiry", controller.BCAPaymentInquiry)
	payment.GET("/ovowallet/lookupnumber", controller.LookUpNumber)
	payment.POST("/ovowallet/account-activation", controller.AccountActivation)
	payment.POST("/ovowallet/activation-status", controller.OvoWalletActivationStatus)
	payment.POST("/ovowallet/account-deactivate", controller.AccountDeActivate)
	payment.GET("/ovowallet/transaction-history", controller.OvoWalletTransactionHistory)
	payment.GET("/ovowallet/get-balance", controller.BalanceInquiry)
	payment.POST("/ovowallet/init/:store_id", controller.OvoWalletInit)
	payment.POST("/ovowallet/charge/:store_id", controller.OvoWalletCharge)
	payment.GET("/ovowallet/debit/status/:so_number", controller.GetOVODebitStatus) // not being used currently
	payment.POST("/ovowallet/order-summary/:store_id", controller.OvoWalletSummary)

	// end-point group orders
	orders := e.Group("/orders")
	orders.GET("/history", controller.GetOrdersHistory)
	orders.GET("/detail/:so_number", controller.GetOrderDetail)

	coupon := e.Group("/coupons")
	coupon.GET("/:store_id", controller.GetCoupons)
	coupon.POST("/:store_id", controller.AddCoupon)
	coupon.DELETE("/:store_id", controller.RemoveCoupon)

	suggest := e.Group("/suggest")
	suggest.GET("/:prefix", controller.GetSuggestion)

	members := e.Group("/members")
	members.GET("/promopage/:membership_location_id", controller.GetMemberPromoPage)
	members.GET("/findus", controller.GetMemberPromoFindUsPage)
	members.GET("/newmemberoffer", controller.GetNewMemberOfferPage)
	members.GET("/membership_locations", controller.GetMembershipLocations)

	controller.InitializeCron()

	/* Commented out because loyalty-back has been replaced with POS payment
	ovo := e.Group("/ovo")
	ovo.POST("/validate", controller.ValidateOvoID)
	ovo.GET("/check_status", controller.CheckOvoStatus)
	ovo.POST("/validate/async", controller.OvoLinkageAsync)*/

	// end-point group digital
	/** Disabled temporary
	digital := e.Group("/digital")
	digital.POST("/checkout/review/:store_id", controller.AddDigitalCheckout)
	digital.GET("/checkout/paymentmethods/:store_id", controller.GetDigitalPaymentMethods)
	/**/

	//// set bad getaway error
	//iris.OnError(http.StatusBadGateway, func(ctx *iris.Context) {
	//	component.NewAppError(http.StatusBadGateway, http.StatusText(http.StatusBadGateway), ctx)
	//})
	//// set not found error
	//iris.OnError(http.StatusNotFound, func(ctx *iris.Context) {
	//	component.NewAppError(http.StatusNotFound, http.StatusText(http.StatusNotFound), ctx)
	//})

	//iris.Listen(config.GetString("host"))
	e.Logger.Fatal(e.Start(config.GetString("host")))
}
