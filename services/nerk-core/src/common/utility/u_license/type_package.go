package u_license

type Package struct {
	Reference PackageReference `json:"reference"`
	License   string           `json:"license"`
}
