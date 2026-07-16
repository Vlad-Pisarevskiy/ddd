package rest

import (
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
)

func NewRouter(h *Handler) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	binding.EnableDecoderDisallowUnknownFields = true

	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())

	r.GET("/healthz", h.Health)

	accounts := r.Group("/accounts")
	{
		accounts.POST("/user", h.OpenUserAccount)
		accounts.POST("/system", h.OpenSystemAccount)
		accounts.GET("/:id", h.GetAccount)
		accounts.POST("/:id/freeze", h.Freeze)
		accounts.POST("/:id/unfreeze", h.Unfreeze)
		accounts.POST("/:id/close", h.Close)
	}

	r.POST("/transfer", h.Transfer)
	r.POST("/deposit", h.Deposit)
	r.POST("/withdraw", h.Withdraw)

	r.GET("/transactions/:id", h.GetTransaction)

	return r
}
