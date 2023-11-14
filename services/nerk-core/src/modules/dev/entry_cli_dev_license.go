package dev

import (
	"fmt"
	"nerk-core/src/common/config"
	"nerk-core/src/common/utility/u_cli"
	"nerk-core/src/common/utility/u_color"
	"nerk-core/src/common/utility/u_ctx/u_ctxtype_cli"
	"nerk-core/src/common/utility/u_error"
	"nerk-core/src/common/utility/u_json"
	"nerk-core/src/common/utility/u_license"
	"os"
	"path/filepath"
)

func CliDevLicense(ctx *u_ctxtype_cli.Context) {

	result := u_license.Gather(ctx, u_license.GatherInstruction{
		IsVerbose: false,
		ServiceList: u_license.ServiceList{
			{
				Name:        "nerk-core",
				PathFile:    config.V.AppRoot + "/go.mod",
				PathPackage: "/home/user/go/pkg/mod",
				ManagerType: u_license.ManagerTypeGo,
			},
			// TODO: reidenzon - Need this?!
			//{
			//	Name:        "nerk-dash",
			//	PathFile:    config.V.AppRoot + "/nerk-dash/package.json",
			//	PathPackage: config.V.AppRoot + "/nerk-dash/node_modules",
			//	ManagerType: u_license.ManagerTypeNode,
			//},
			{
				Name:        "nerk-web",
				PathFile:    config.V.AppRoot + "/nerk-web/package.json",
				PathPackage: config.V.AppRoot + "/nerk-web/node_modules",
				ManagerType: u_license.ManagerTypeNode,
			},
		},
	})

	u_cli.PrintLn("")

	filename := "/tmp/licenses.json"
	file := config.V.AppRoot + filename
	u_cli.Print(fmt.Sprintf("Writing to file [%s]... ", u_color.CliYellow(file)))

	err := os.MkdirAll(filepath.Dir(file), os.ModePerm)
	u_error.Handle(err)

	err = os.WriteFile(file, u_json.EncodeIndent(result.ServiceList), os.ModePerm)
	u_error.Handle(err)

	u_cli.PrintEndOk()

	// TODO: reidenzon - Load HOST path from ENVs
	fileRelative := "/src/romandmitri/nerk/services/nerk-core"
	u_cli.PrintLn("")
	u_cli.Print(fmt.Sprintf("Folder [%s]... ", u_color.CliCyan("file://"+filepath.Dir(fileRelative+filename))))
	u_cli.PrintEndOk()
	u_cli.Print(fmt.Sprintf("File [%s]... ", u_color.CliCyan("file://"+fileRelative+filename)))
	u_cli.PrintEndOk()

	u_cli.PrintLn("")
	u_cli.PrintLn("...done!")
}
