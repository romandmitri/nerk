package u_license

import "sort"

type PackageReferenceList []PackageReference

func (rl PackageReferenceList) Sort() {
	sort.SliceStable(rl, func(i, j int) bool {
		return rl[i] < rl[j]
	})
}
