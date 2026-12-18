package execution

import (
	"os/exec"
	"strings"
)

func CommandRunApp(app string,parameters string ,Commandinput string) (string, error) {
	cmd := exec.Command(app , parameters)
	cmd.Stdin = strings.NewReader(Commandinput)
	var out strings.Builder
	cmd.Stdout = &out
	err := cmd.Run()
	if err != nil {
		return "", err 
	}
	return out.String(), nil
}