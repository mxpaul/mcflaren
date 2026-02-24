package main

import (
	"github.com/mxpaul/gaap"

	"github.com/mxpaul/mcflaren/cmd/mcflaren-server/app"
)

func main() {
	gaap.Run[app.Config](&app.App{})
}
