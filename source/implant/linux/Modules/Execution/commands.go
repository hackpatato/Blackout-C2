package execution

import (
	"os/exec"
	"strings"
)
// this is for running commands. 
func CommandRunApp(Commandinput string) (string, error) {
	cmd := exec.Command(Commandinput)
	cmd.Stdin = strings.NewReader(Commandinput)
	var out strings.Builder
	cmd.Stdout = &out
	err := cmd.Run()
	if err != nil {
		return "", err 
	}
	return out.String(), nil
}