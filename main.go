package main

import (
	_ "github.com/wavexzore/clavis/internal/packed"

	_ "github.com/gogf/gf/contrib/drivers/pgsql/v2"
	"github.com/gogf/gf/v2/os/gctx"

	"github.com/wavexzore/clavis/internal/cmd"
)

func main() {
	cmd.Main.Run(gctx.GetInitCtx())
}
