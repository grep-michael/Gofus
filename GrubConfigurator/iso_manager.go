package grubconfigurator

import (
	globalconfig "Gofus/GlobalConfig"
	"Gofus/Utils"
	"fmt"
	"log"
	"os"
)

type ISO struct {
	MountDirectory string
	RawFilePath    string
	config         *globalconfig.Config
}

func NewISO(rawPath string) *ISO {
	return &ISO{
		RawFilePath: rawPath,
		config:      globalconfig.GetGlobalState(),
	}
}

func (iso *ISO) Unmount() {
	if iso.config.Verbose {
		fmt.Printf("Unmounting %s\n", iso.MountDirectory)
	}

	stdout, stderr, err := Utils.Run_command("sudo", "umount", iso.MountDirectory)

	if err != nil {
		fmt.Printf("failed to mount ISO\nstdout:%s\nstderr:%s\n\n", stdout, stderr)
		log.Fatalf("failed to mount ISO\nstdout:%s\nstderr:%s\n\n", stdout, stderr)
	}
}

func (iso *ISO) Mount() {
	iso.generateMountDriectory()
	if iso.config.Verbose {
		fmt.Printf("Mounting %s\n", iso.MountDirectory)
	}
	stdout, stderr, err := Utils.Run_command("sudo", "-o", "loop", iso.RawFilePath, iso.MountDirectory)

	if err != nil {
		fmt.Printf("failed to mount ISO\nstdout:%s\nstderr:%s\n\n", stdout, stderr)
		log.Fatalf("failed to mount ISO\nstdout:%s\nstderr:%s\n\n", stdout, stderr)
	}
}
func (iso *ISO) generateMountDriectory() {
	tmp, err := os.MkdirTemp("", "GrubConfigurator-*")
	if err != nil {
		fmt.Println("Failed to make Temp folder for looping iso files")
		log.Fatalln("Failed to make Temp folder for looping iso files")
	}

	if iso.config.Verbose {
		fmt.Printf("Created tmp dir %s\n", tmp)
	}
	iso.MountDirectory = tmp
}
