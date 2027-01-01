package skillfiles_test

import (
	"fmt"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/skillfiles"
)

func ExampleLibrary_Find() {
	library := skillfiles.NewLibrary(skillfiles.UserFolder("", "/home/nobody"))
	_, err := library.Find(skillfiles.Skill{Name: "disk-check"})
	fmt.Println(err)
	// Output: the skill has no folder: "disk-check"
}
