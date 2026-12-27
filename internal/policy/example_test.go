package policy_test

import (
	"fmt"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/policy"
)

func ExamplePolicy_Allows() {
	chosen := policy.Policy{Level: policy.Allowlist, Allowlist: []policy.Entry{"ls", "wc", "docker ps"}}
	for _, command := range []string{"ls -l /srv | wc -l", "docker ps", "docker rm web", "ls > files"} {
		fmt.Println(command, chosen.Allows("deploy", command))
	}
	// Output:
	// ls -l /srv | wc -l true
	// docker ps true
	// docker rm web false
	// ls > files false
}

func ExamplePolicy_WithLine() {
	extended, err := policy.Policy{Level: policy.Allowlist}.WithLine("deploy", "docker ps")
	fmt.Println(extended.Allowlist, err)
	fmt.Println(extended.Allows("deploy", "docker ps"), extended.Allows("deploy", "docker ps -a"))
	// Output:
	// [docker ps] <nil>
	// true false
}

func ExampleMayHideCommand() {
	fmt.Println(policy.MayHideCommand("a=s; b=udo; $a$b id"))
	fmt.Println(policy.MayHideCommand("ls $HOME | wc -l"))
	// Output:
	// true
	// false
}

func ExampleInvokesOtherUser() {
	for _, command := range []string{"ls && sudo reboot", "sh -c 'sudo reboot'", "ls /etc | grep sudo", "make deploy"} {
		fmt.Println(command, policy.InvokesOtherUser(command))
	}
	// Output:
	// ls && sudo reboot true
	// sh -c 'sudo reboot' true
	// ls /etc | grep sudo false
	// make deploy false
}
