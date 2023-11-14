package u_license

import (
	"nerk-core/src/common/utility/u_ctx/u_ctxtype_cli"
	"os"
	"strings"

	"nerk-core/src/common/utility/u_error"
	"nerk-core/src/common/utility/u_string"
)

// ProcessorGo implements Processor interface.
type ProcessorGo struct {
	Ctx     *u_ctxtype_cli.Context
	Service Service
}

// ReadPackageReferenceList implements Processor.ReadPackageReferenceList method.
func (p *ProcessorGo) ReadPackageReferenceList() PackageReferenceList {
	data, err := os.ReadFile(p.Service.PathFile)
	u_error.Handle(err)
	return p.ParsePackageReferenceListFromLines(strings.Split(string(data), "\n"))
}

func (p *ProcessorGo) ParsePackageReferenceListFromLines(lines []string) PackageReferenceList {

	list := PackageReferenceList{}

	isRead := false

	for _, line := range lines {
		line = strings.TrimSpace(line)

		if len(line) == 0 {
			continue
		}

		if isRead == false && line == "require (" {
			isRead = true
			continue
		}

		if isRead == true && line == ")" {
			break
		}

		if isRead == true && !strings.HasSuffix(line, "indirect") {
			list = append(list, PackageReference(line))
		}
	}

	return list
}

// GetLicenseCore implements Processor.GetLicenseCore method.
func (p *ProcessorGo) GetLicenseCore() PackageList {
	list := PackageList{}
	list = append(list, Package{
		Reference: "go",
		License: `Copyright (c) 2009 The Go Authors. All rights reserved.

Redistribution and use in source and binary forms, with or without
modification, are permitted provided that the following conditions are
met:

   * Redistributions of source code must retain the above copyright
notice, this list of conditions and the following disclaimer.
   * Redistributions in binary form must reproduce the above
copyright notice, this list of conditions and the following disclaimer
in the documentation and/or other materials provided with the
distribution.
   * Neither the name of Google Inc. nor the names of its
contributors may be used to endorse or promote products derived from
this software without specific prior written permission.

THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS
"AS IS" AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT
LIMITED TO, THE IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR
A PARTICULAR PURPOSE ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT
OWNER OR CONTRIBUTORS BE LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL,
SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT
LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES; LOSS OF USE,
DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON ANY
THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
(INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.`,
	})
	return list
}

// GetLicense implements Processor.GetLicense method.
func (p *ProcessorGo) GetLicense(ref PackageReference) *Package {
	return p.getLicenseViaLocal(ref)
}

func (p *ProcessorGo) getLicenseViaLocal(ref PackageReference) *Package {
	pkg, ver := ref.Split()
	path := p.Service.PathPackage + "/" + u_string.UpperToBangLower(pkg) + "@" + ver

	for _, file := range []string{
		"LICENSE",
		"LICENSE.md",
		"LICENSE.txt",
	} {

		data, err := os.ReadFile(path + "/" + file)
		if err == nil {
			return &Package{
				Reference: ref,
				License:   string(data),
			}
		}
	}

	return nil
}
