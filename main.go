package main

import (
	"embed"
	"io/fs"
	"log"

	"ganigeorgiev.com/pocketbase/pocketbase"
	"ganigeorgiev.com/pocketbase/pocketbase/apis"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/plugins/migratecmd"

	"pdnode.com/x/pidanchat/internal/chat"
	_ "pdnode.com/x/pidanchat/migrations"
)

//go:embed all:frontend/build
var web embed.FS

func main() {
	app := pocketbase.NewWithConfig(pocketbase.Config{DefaultDataDir: "pidan_data"})
	migratecmd.MustRegister(app, app.RootCmd, migratecmd.Config{
		Automigrate: app.IsDev(),
	})

	chat.Hooks(app)
	app.OnServe().BindFunc(func(e *core.ServeEvent) error {
		dist, err := fs.Sub(web, "frontend/build")
		if err != nil {
			return err
		}
		chat.Register(e.Router)
		if _, err := fs.Stat(dist, "docs/index.html"); err == nil {
			docs, err := fs.Sub(dist, "docs")
			if err != nil {
				return err
			}
			e.Router.GET("/docs/{path...}", apis.Static(docs, false))
		}
		e.Router.GET("/{path...}", apis.Static(dist, true))
		return e.Next()
	})
	if err := app.Start(); err != nil {
		log.Fatal(err)
	}
}
