package routes

import (
	"github.com/buexplain/zcexample/app/controllers"
	"github.com/buexplain/zcexample/app/middleware"
	"github.com/buexplain/zckg/zcconfig"
	"github.com/buexplain/zckg/zchttp"
)

func Api(router *zchttp.Router) {
	router.Use(middleware.Logger)

	// 页面与静态资源（HTTP/2 服务端推送演示）
	router.GET("/", controllers.Page)
	router.GET("/assets/{file}", controllers.Asset)

	// JSON API：users CRUD 与文件上传
	users := router.Group("/users")
	users.GET("", controllers.UserList)
	users.GET("/{id}", controllers.UserDetail)
	users.POST("", controllers.UserCreate)
	users.PUT("/{id}", controllers.UserUpdate)
	users.DELETE("/{id}", controllers.UserDelete)
	router.POST("/upload", controllers.Upload)

	// 路由形态演示：可选参数（短路径 + 必选参数双注册）与通配尾段 {path...}
	router.GET("/greet", controllers.Greet)
	router.GET("/greet/{name}", controllers.Greet)
	router.GET("/proxy/{path...}", controllers.Proxy)

	// 实时能力：Server-Sent Events 与 WebSocket
	router.GET("/sse", controllers.Sse)
	router.GET("/ws", controllers.Websocket)

	if zcconfig.Config("app.env", "prod") != "prod" {
		// 非生产环境，注册文档接口
		router.GET("/doc", controllers.Doc)
	}
}
