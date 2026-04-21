package webpreview

import (
	"errors"
	"os"
	"os/exec"
)

func RunBuild(pm PackageManager, cwd string) error {
	cmd := exec.Command(string(pm), "run", "build")
	cmd.Dir = cwd
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	
	// Add NODE_ENV=production to existing environment
	cmd.Env = append(os.Environ(), "NODE_ENV=production")

	err := cmd.Run()
	if err != nil {
		return errors.New("Build failed. Fix the errors above, or use --no-build to skip building.")
	}
	return nil
}
