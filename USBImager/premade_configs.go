package usbimager

import (
	formatconfig "Gofus/USBImager/FormatConfig"
	"Gofus/Utils"
	"fmt"
	"log"
	"os"
)

func NewGPTFat32BootAndNTFSSystem(inFile, outFile string) *formatconfig.DiskImage {
	cfgJson := GenerateConfigJsonFromTemplate(inFile, outFile, `{
		"label":"gpt",
		"label_id":"0x12345678",
		"units":"sectors",
		"inFile":"{{.InFile}}",
		"outFile":"{{.OutFile}}",
		"partitions":[
			{
				"label":"BOOT",
				"StartAt":2048,
				"Size":100000,
				"Type":"EFI System",
				"Bootable":true,
				"LoopPath":"",
				"MountPath":"",
				"Grub":{
					"BIOS":true,
                  	"UEFI":true,
					"Redirect":"SYSTEM",
					"PartitionModule":["ntfs"]
				}
			},
			{
				"label":"SYSTEM",
				"Type":"Microsoft Basic Data",
				"LoopPath":"",
				"MountPath":"",
				"ISOPARTITION":true
			}
		]
	}`)

	cfg, err := formatconfig.NewDiskImageFromJSON(cfgJson)

	if err != nil {
		fmt.Println(err)
		return nil
	}
	return cfg

}

func NewMBRFat32BootAndNTFSSystem(inFile, outFile string) *formatconfig.DiskImage {
	cfgJson := GenerateConfigJsonFromTemplate(inFile, outFile, `{
		"label":"dos",
		"label_id":"0x12345678",
		"units":"sectors",
		"inFile":"{{.InFile}}",
		"outFile":"{{.OutFile}}",
		"partitions":[
			{
				"label":"BOOT",
				"StartAt":2048,
				"Size":100000,
				"Type":"W95 FAT32 (LBA)",
				"Bootable":true,
				"LoopPath":"",
				"MountPath":"",
				"Grub":{
					"BIOS":true,
                  	"UEFI":true,
					"Redirect":"SYSTEM",
					"PartitionModule":["ntfs"]
				}
			},
			{
				"label":"SYSTEM",
				"Type":"HPFS/NTFS/exFAT",
				"LoopPath":"",
				"MountPath":"",
				"ISOPARTITION":true
			}
		]
	}`)

	cfg, err := formatconfig.NewDiskImageFromJSON(cfgJson)

	if err != nil {
		fmt.Println(err)
		return nil
	}
	return cfg

}

func NewMBRFat32BootAndExt4System(inFile, outFile string) *formatconfig.DiskImage {
	cfgJson := GenerateConfigJsonFromTemplate(inFile, outFile, `{
		"label":"dos",
		"label_id":"0x12345678",
		"units":"sectors",
		"inFile":"{{.InFile}}",
		"outFile":"{{.OutFile}}",
		"partitions":[
			{
				"label":"BOOT",
				"StartAt":2048,
				"Size":100000,
				"Type":"W95 FAT32 (LBA)",
				"Bootable":true,
				"LoopPath":"",
				"MountPath":"",
				"Grub":{
					"BIOS":true,
                  	"UEFI":true,
					"Redirect":"SYSTEM",
					"PartitionModule":[]
				}
			},
			{
				"label":"SYSTEM",
				"Type":"Linux",
				"LoopPath":"",
				"MountPath":"",
				"ISOPARTITION":true
			}
		]
	}`)

	cfg, err := formatconfig.NewDiskImageFromJSON(cfgJson)

	if err != nil {
		fmt.Println(err)
		return nil
	}
	return cfg

}

func LoadConfigFromFile(file, inFile, outFile string) *formatconfig.DiskImage {
	jsonBytes, err := os.ReadFile(file)
	if err != nil {
		fmt.Printf("Failed to read config file\n")
		log.Fatalf("Failed to read config file\n")
	}
	cfgJson := GenerateConfigJsonFromTemplate(inFile, outFile, string(jsonBytes))
	cfg, err := formatconfig.NewDiskImageFromJSON(cfgJson)
	if err != nil {
		fmt.Println(err)
		return nil
	}
	return cfg
}

func GenerateConfigJsonFromTemplate(inFile, outFile, jsonTemplate string) string {
	data := struct {
		InFile  string
		OutFile string
	}{
		InFile:  inFile,
		OutFile: outFile,
	}
	out := Utils.BuildTemplate(data, jsonTemplate)
	return out
}
