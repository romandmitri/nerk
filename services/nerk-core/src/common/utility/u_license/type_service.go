package u_license

import "nerk-core/src/common/utility/u_ctx/u_ctxtype_cli"

type Service struct {

	// Name is technical service name, ie: "nerk-core"
	Name string `json:"name"`

	// PathFile is absolute path to dependencies file, ie: "/src/nerk-core/go.mod"
	PathFile string `json:"pathFile"`

	// PathPackage is absolute path to packages, ie: "/home/user/go/pkg/mod/"
	PathPackage string `json:"pathPackage"`

	// Packages is the determined list.
	Packages PackageList `json:"packageList"`

	// ManagerType is type of ManagerType for this Service.
	ManagerType ManagerType `json:"managerType"`
}

func (ss Service) GetProcessor(ctx *u_ctxtype_cli.Context) Processor {
	return ss.ManagerType.GetProcessor(ctx, ss)
}
