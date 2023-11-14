package u_license

type Processor interface {

	// ReadPackageReferenceList should read PackageReferenceList from Service.PathFile file.
	ReadPackageReferenceList() PackageReferenceList

	// GetLicense should get license (as Package) for given PackageReference.
	GetLicense(PackageReference) *Package

	// GetLicenseCore should return core packages associated with services, ie: "go" license file.
	GetLicenseCore() PackageList
}
