package service

import (
	"os"
	"os/exec"
	"strconv"
)

func callScript(script string, protocol string, localIP string, localPort int, remoteIP string, remotePort int) error {
	cmd := exec.Command(script, protocol, localIP, strconv.Itoa(localPort), remoteIP, strconv.Itoa(remotePort))
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
