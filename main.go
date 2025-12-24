package main

import (
	"blogx_service/core"
	"blogx_service/flags"
	"blogx_service/global"
)

func main() {
	flags.Parse()
	global.Config = core.ReadConfig()
	core.InitLogrus()
	global.DB = core.InitDB()
}
