package commands

import (
	"github.com/buexplain/zcexample/app/commands/cGenModel"
	"github.com/buexplain/zcexample/app/commands/cHttp"
	"github.com/buexplain/zcexample/app/commands/cPushClient"
	_ "github.com/buexplain/zcexample/config"
	"github.com/urfave/cli/v3"
)

var Cmd = &cli.Command{
	Commands: []*cli.Command{
		cHttp.Server,
		cGenModel.Model,
		cPushClient.Client,
	},
}
