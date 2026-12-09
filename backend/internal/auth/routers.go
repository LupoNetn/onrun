package auth

import (
	"github.com/gin-gonic/gin"
	"github.com/luponetn/onrun/internal/jwt"
)

type Router struct {
	handler *Handler
	jwtMgr  *jwt.Manager
	router  gin.IRouter
}

func NewRouter(handler *Handler, jwtMgr *jwt.Manager, router gin.IRouter) *Router {
	return &Router{
		handler: handler,
		jwtMgr:  jwtMgr,
		router:  router,
	}
}

func (r *Router) SetupRoutes() {
	authGroup := r.router.Group("/auth")
	{
		authGroup.POST("/register", r.handler.Register)
		authGroup.POST("/login", r.handler.Login)
		authGroup.POST("/refresh", r.handler.Refresh)
		authGroup.GET("/me", AuthMiddleware(r.jwtMgr), r.handler.Me)
	}
}
