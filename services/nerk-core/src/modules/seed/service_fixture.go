package seed

import (
	"fmt"
	"nerk-core/src/common/utility/u_email"
	"nerk-core/src/common/utility/u_guid"
	"nerk-core/src/common/utility/u_string"
	"strings"
)

func FixtureEmployeeName() string {
	return fmt.Sprintf("%s %s", nameListFirst.Random(), nameListLast.Random())
}

func FixtureScheduleName() string {
	hash := strings.ToUpper(u_guid.NewShort().String())
	return fmt.Sprintf("Schedule #%s", hash)
}

func FixtureSchoolName() string {
	hash := strings.ToUpper(u_guid.NewShort().String())
	return fmt.Sprintf("School #%s", hash)
}

func FixtureTermName() string {
	hash := strings.ToUpper(u_guid.NewShort().String())
	return fmt.Sprintf("Term #%s", hash)
}

func FixtureUserEmail() u_email.Email {
	return "demo+" + u_email.Email(u_guid.NewShort()+"@nerk.ca")
}

func FixtureUserName() string {
	return fmt.Sprintf("%s %s", nameListFirst.Random(), nameListLast.Random())
}

var nameListFirst = u_string.StringList{
	"Al",
	"Alma",
	"Alícia",
	"Bertha",
	"Brandon",
	"Brooke",
	"Cecil",
	"Christa",
	"Clifford",
	"Daryl",
	"Denise",
	"Dianne",
	"Dolores",
	"Drew",
	"Edith",
	"Ellen",
	"Erik",
	"Floyd",
	"Frances",
	"Frederick",
	"Germain",
	"Grant",
	"Helene",
	"Herbert",
	"Jaime",
	"Len",
	"Leão",
	"Lindsay",
	"Line",
	"Louis",
	"Lucille",
	"Malcolm",
	"Marie",
	"Marie-Claude",
	"Mei",
	"Myriam",
	"Nigel",
	"Nikki",
	"Renald",
	"Robin",
	"Rod",
	"Samantha",
	"Sean",
	"Shane St",
	"Stacy",
	"Stanley",
	"Syed",
	"Vernon",
	"Wm",
	"Yvonne",
}

var nameListLast = u_string.StringList{
	"Begin",
	"Bertrand",
	"Best",
	"Bouffard",
	"Carlson",
	"Carpenter",
	"Choi",
	"Dhaliwal",
	"Dupont",
	"Edwards",
	"Erickson",
	"Fong",
	"Forbes",
	"Fuller",
	"Gamache",
	"Girard",
	"Gravel",
	"Gray",
	"Green",
	"Grenier",
	"Hamilton",
	"Ho",
	"Hogan",
	"Huot",
	"Kwan",
	"Lachance",
	"Lapointe",
	"Le",
	"Legare",
	"Lynch",
	"Marcotte",
	"Marquis",
	"May",
	"Newton",
	"Olsen",
	"Parsons",
	"Pepin",
	"Pierre",
	"Potter",
	"Pratt",
	"Provost",
	"Robichaud",
	"Ross",
	"Savard",
	"Shannon",
	"Snow",
	"Spencer",
	"Stanley",
	"Talbot",
	"Walton",
}
