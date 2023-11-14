package u_license

import (
	"nerk-core/src/common/utility/u_ctx/u_ctxtype_cli"
	"nerk-core/src/common/utility/u_error"
	"nerk-core/src/common/utility/u_json"
	"nerk-core/src/common/utility/u_string"
	"os"
)

// ProcessorNode implements Processor interface.
type ProcessorNode struct {
	Ctx           *u_ctxtype_cli.Context
	SourceService Service
}

// ReadPackageReferenceList implements Processor.ReadPackageReferenceList method.
func (p *ProcessorNode) ReadPackageReferenceList() PackageReferenceList {
	data, err := os.ReadFile(p.SourceService.PathFile)
	u_error.Handle(err)

	var js struct {
		Dependencies map[string]string `json:"Dependencies"`
	}
	u_json.Decode(data, &js)

	return p.ParsePackageReferenceListFromLines(js.Dependencies)
}

func (p *ProcessorNode) ParsePackageReferenceListFromLines(lines map[string]string) PackageReferenceList {
	list := PackageReferenceList{}
	for pkg, ver := range lines {
		list = append(list, PackageReference(pkg+" "+ver))
	}
	list.Sort()
	return list
}

// GetLicenseCore implements Processor.GetLicenseCore method.
func (p *ProcessorNode) GetLicenseCore() PackageList {
	return PackageList{}
}

// GetLicense implements Processor.GetLicense method.
func (p *ProcessorNode) GetLicense(ref PackageReference) *Package {
	return p.getLicenseViaLocal(ref)
}

func (p *ProcessorNode) getLicenseViaLocal(ref PackageReference) *Package {
	pkg, _ := ref.Split()
	path := p.SourceService.PathPackage + "/" + pkg

	for _, file := range []string{
		"LICENSE",
		"LICENSE.md",
		"LICENSE.txt",
		"license",
	} {

		data, err := os.ReadFile(path + "/" + file)
		if err != nil {
			continue
		}

		return &Package{
			Reference: ref,
			License:   string(data),
		}
	}

	// At this point, LICENSE file was NOT found... so just check the "license" key, last resort!
	data, err := os.ReadFile(path + "/package.json")
	if err != nil {
		return nil
	}

	var js struct {
		License *string `json:"license,omitempty"`
	}

	err = u_json.DecodeWithError(data, &js)
	if err != nil {
		return nil
	}

	if !u_string.IsEmpty(js.License) {
		return &Package{
			Reference: ref,
			License:   *js.License,
		}
	}

	return nil
}
