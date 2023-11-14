package u_license

import (
	"fmt"
	"nerk-core/src/common/utility/u_cli"
	"nerk-core/src/common/utility/u_color"
	"nerk-core/src/common/utility/u_ctx/u_ctxtype_cli"
)

type GatherInstruction struct {
	IsVerbose   bool
	ServiceList ServiceList
}

type GatherResult struct {
	ServiceList ServiceList
}

func Gather(ctx *u_ctxtype_cli.Context, in GatherInstruction) GatherResult {

	result := GatherResult{
		ServiceList: ServiceList{},
	}

	// TODO: reidenzon - Make this a GO routine!

	u_cli.PrintLn("Sources...")
	for _, s := range in.ServiceList {

		u_cli.PrintLn("")
		u_cli.PrintLn("Source...")
		u_cli.PrintLn(fmt.Sprintf("File... [%s]", u_color.CliYellow(s.PathFile)))
		u_cli.PrintLn(fmt.Sprintf("Type... [%s]", s.ManagerType.GetCliColor()))

		u_cli.PrintLn("")
		u_cli.PrintLn("Processor...")
		processor := s.GetProcessor(ctx)

		u_cli.PrintLn("Packages...")
		for _, pkg := range processor.GetLicenseCore() {
			u_cli.PrintLn(fmt.Sprintf("  ↳ Core... [%s]", pkg.Reference.GetCliColor()))
			s.Packages = append(s.Packages, pkg)
			if in.IsVerbose {
				u_cli.PrintLn(fmt.Sprintf("  ↳ License... [%s]", u_color.CliYellow(pkg.License)))
			}
		}
		for _, ref := range processor.ReadPackageReferenceList() {
			u_cli.Print(fmt.Sprintf("  ↳ Package... [%s]... ", ref.GetCliColor()))
			pkg := processor.GetLicense(ref)
			if pkg != nil {
				u_cli.PrintEndOk()
			} else {
				u_cli.PrintEndFail()
				continue
			}
			s.Packages = append(s.Packages, *pkg)
			if in.IsVerbose {
				u_cli.PrintLn(fmt.Sprintf("  ↳ License... [%s]", u_color.CliYellow(pkg.License)))
			}
		}
		result.ServiceList = append(result.ServiceList, s)
	}

	return result
}
