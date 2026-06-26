package main

import(
	"banking-app/database"
	"banking-app/router"
)

func main()  {
	database.ConnectDatabase()
	r:= router.SetRouter()
	r.Run(":8080")
}