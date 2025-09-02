package main

import (
	globalconfig "Gofus/GlobalConfig"
	usbimager "Gofus/USBImager"
	formatconfig "Gofus/USBImager/FormatConfig"
	"fmt"
	"log"
	"os"
)

func configureLogging() {
	log_file := "./gofus.log"
	os.RemoveAll(log_file)
	LOGFILE, err := os.OpenFile(log_file, os.O_CREATE|os.O_WRONLY, 0666)
	if err != nil {
		log.Fatal(err)
	}
	InitLoging("Gofus: ", "	", LOGFILE)
}

func main() {
	configureLogging()
	globalconfig.InitGobalConfig()
	cfg := globalconfig.GetGlobalState()

	switch cfg.Action {
	case "format":
		FormatMain()
	case "configure":
		fmt.Println("config test")
	}

}

func ConfigureMain() {
	cfg := globalconfig.GetGlobalState()
	inFile := cfg.InFile
	if inFile == "" {
		fmt.Fprintf(os.Stderr, "Infile not specified!\n")
		os.Exit(1)
	}
}

func FormatMain() {
	cfg := globalconfig.GetGlobalState()
	inFile := cfg.InFile
	outFile := cfg.OutFile
	if inFile == "" || outFile == "" {
		fmt.Fprintf(os.Stderr, "Infile/OutFile not specified!\n")
		os.Exit(1)
	}
	imager := usbimager.NewUSBImager()
	var imagercfg *formatconfig.DiskImage

	if cfg.ConfigFile == "" {
		imagercfg = usbimager.NewMBRFat32BootAndExt4System(inFile, outFile)
	} else {
		imagercfg = usbimager.LoadConfigFromFile(cfg.ConfigFile, inFile, outFile)
	}
	err := imager.ImageUSB(imagercfg)
	fmt.Println(err)
}
