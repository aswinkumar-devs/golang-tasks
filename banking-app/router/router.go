package router

import(
	"banking-app/handler"
	"github.com/gin-gonic/gin"
)

func SetRouter() *gin.Engine {
	r := gin.Default() //create gin Engine
	r.POST("/api/register", handler.Register) //setting that it must be POST & /api/rigister - is setting routes

	return r
}