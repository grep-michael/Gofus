package usbimager

import (
	"fmt"
	"strings"
	"text/template"
)

// PartitionType represents a partition type code (MBR hex or GPT GUID)
type PartitionType string

// Partition type constants (MBR)
const (
	// MBR codes
	FAT12             PartitionType = "01"
	FAT16Small        PartitionType = "04"
	Extended          PartitionType = "05"
	FAT16             PartitionType = "06"
	HPFS_NTFS_exFAT   PartitionType = "07"
	W95_FAT32         PartitionType = "0B"
	W95_FAT32_LBA     PartitionType = "0C"
	W95_Extended_LBA  PartitionType = "0F"
	HiddenFAT12       PartitionType = "11"
	HiddenFAT16       PartitionType = "16"
	HiddenHPFS_NTFS   PartitionType = "17"
	LinuxSwap_Solaris PartitionType = "82"
	Linux             PartitionType = "83"
	LinuxExtended     PartitionType = "85"
	LinuxLVM          PartitionType = "8E"
	FreeBSD           PartitionType = "A5"
	OpenBSD           PartitionType = "A6"
	NeXTSTEP          PartitionType = "A7"
	UFS_Darwin        PartitionType = "A8"
	DarwinBoot        PartitionType = "AB"
	EFI_FAT           PartitionType = "EF"
	LinuxRAID         PartitionType = "FD"
)

// GPT partition type GUIDs (from UEFI spec / OS vendors)
const (
	// UEFI & Microsoft
	GPT_EFI_System      PartitionType = "c12a7328-f81f-11d2-ba4b-00a0c93ec93b" // EFI System (FAT32)
	GPT_MicrosoftRes    PartitionType = "e3c9e316-0b5c-4db8-817d-f92df00215ae" // Microsoft Reserved
	GPT_BasicData       PartitionType = "ebd0a0a2-b9e5-4433-87c0-68b6b72699c7" // Microsoft Basic Data (NTFS/exFAT)
	GPT_MicrosoftLDM    PartitionType = "5808c8aa-7e8f-42e0-85d2-e1e90434cfb3" // MS LDM metadata
	GPT_MicrosoftLDMVol PartitionType = "af9b60a0-1431-4f62-bc68-3311714a69ad" // MS LDM volume

	// Linux
	GPT_LinuxFilesys PartitionType = "0fc63daf-8483-4772-8e79-3d69d8477de4"
	GPT_LinuxSwap    PartitionType = "0657fd6d-a4ab-43c4-84e5-0933c84b4f4f"
	GPT_LinuxLVM     PartitionType = "e6d6d379-f507-44c2-a23c-238f2a3df928"
	GPT_LinuxRAID    PartitionType = "a19d880f-05fc-4d3b-a006-743f0f84911e"

	// BSD
	GPT_FreeBSD PartitionType = "516e7cb4-6ecf-11d6-8ff8-00022d09712b"
	GPT_OpenBSD PartitionType = "824cc7a0-36a8-11e3-890a-952519ad3f61"
	GPT_NetBSD  PartitionType = "49f48d32-b10e-11dc-b99b-0019d1879648"

	// Apple
	GPT_AppleHFS  PartitionType = "48465300-0000-11aa-aa11-00306543ecac"
	GPT_AppleAPFS PartitionType = "7c3457ef-0000-11aa-aa11-00306543ecac"
	GPT_AppleUFS  PartitionType = "55465300-0000-11aa-aa11-00306543ecac"
)

// PartitionNameToCode maps human names to codes
var PartitionNameToCode = map[string]PartitionType{
	// MBR
	"FAT12":                 FAT12,
	"FAT16 (<32M)":          FAT16Small,
	"Extended":              Extended,
	"FAT16":                 FAT16,
	"HPFS/NTFS/exFAT":       HPFS_NTFS_exFAT,
	"W95 FAT32":             W95_FAT32,
	"W95 FAT32 (LBA)":       W95_FAT32_LBA,
	"W95 Extended (LBA)":    W95_Extended_LBA,
	"Hidden FAT12":          HiddenFAT12,
	"Hidden FAT16":          HiddenFAT16,
	"Hidden HPFS/NTFS":      HiddenHPFS_NTFS,
	"Linux swap / Solaris":  LinuxSwap_Solaris,
	"Linux":                 Linux,
	"Linux extended":        LinuxExtended,
	"Linux LVM":             LinuxLVM,
	"FreeBSD":               FreeBSD,
	"OpenBSD":               OpenBSD,
	"NeXTSTEP":              NeXTSTEP,
	"UFS Darwin":            UFS_Darwin,
	"Darwin boot":           DarwinBoot,
	"EFI (FAT-12/16/32)":    EFI_FAT,
	"Linux raid autodetect": LinuxRAID,

	// GPT
	"EFI System":           GPT_EFI_System,
	"Microsoft Reserved":   GPT_MicrosoftRes,
	"Microsoft Basic Data": GPT_BasicData,
	"Linux filesystem":     GPT_LinuxFilesys,
	"Linux swap":           GPT_LinuxSwap,
	"GTP Linux LVM":        GPT_LinuxLVM,
	"Linux RAID":           GPT_LinuxRAID,
	"GTP FreeBSD":          GPT_FreeBSD,
	"GTP OpenBSD":          GPT_OpenBSD,
	"NetBSD":               GPT_NetBSD,
	"Apple HFS+":           GPT_AppleHFS,
	"Apple APFS":           GPT_AppleAPFS,
	"Apple UFS":            GPT_AppleUFS,
}

// MkfsCommands maps partition types to mkfs commands
var MkfsCommands = map[PartitionType]string{
	// FAT filesystems
	FAT12:         "mkfs.vfat -F 12 -n {{.Label}} {{.Device}}",
	FAT16Small:    "mkfs.vfat -F 16 -n {{.Label}} {{.Device}}",
	FAT16:         "mkfs.vfat -F 16 -n {{.Label}} {{.Device}}",
	W95_FAT32:     "mkfs.vfat -F 32 -n {{.Label}} {{.Device}}",
	W95_FAT32_LBA: "mkfs.vfat -F 32 -n {{.Label}} {{.Device}}",
	EFI_FAT:       "mkfs.vfat -F 32 -n {{.Label}} {{.Device}}",

	// GPT EFI System Partition
	GPT_EFI_System: "mkfs.vfat -F 32 -n {{.Label}} {{.Device}}",

	// NTFS/exFAT
	HPFS_NTFS_exFAT: "mkfs.ntfs -Q s 4096 -H 255 -S 63 -L {{.Label}} {{.Device}}",
	HiddenHPFS_NTFS: "mkfs.ntfs -F -L {{.Label}} {{.Device}}",
	GPT_BasicData:   "mkfs.ntfs -Q s 4096 -H 255 -S 63 -L {{.Label}} {{.Device}}",

	// Linux filesystems
	Linux:             "mkfs.ext4 -F -L {{.Label}} {{.Device}}",
	LinuxSwap_Solaris: "mkswap -L {{.Label}} {{.Device}}",
	LinuxLVM:          "", // LVM handled separately
	LinuxRAID:         "", // RAID handled separately

	// GPT Linux
	GPT_LinuxFilesys: "mkfs.ext4 -F -L {{.Label}} {{.Device}}",
	GPT_LinuxSwap:    "mkswap -L {{.Label}} {{.Device}}",
	GPT_LinuxLVM:     "",
	GPT_LinuxRAID:    "",

	// BSD
	FreeBSD:     "newfs -L {{.Label}} {{.Device}}",
	OpenBSD:     "newfs -L {{.Label}} {{.Device}}",
	GPT_FreeBSD: "newfs -L {{.Label}} {{.Device}}",
	GPT_OpenBSD: "newfs -L {{.Label}} {{.Device}}",
	GPT_NetBSD:  "newfs -L {{.Label}} {{.Device}}",

	// Apple
	GPT_AppleHFS:  "mkfs.hfsplus -v {{.Label}} {{.Device}}",
	GPT_AppleAPFS: "mkfs.apfs -v {{.Label}} {{.Device}}", // requires apfs tools
	GPT_AppleUFS:  "newfs -v {{.Label}} {{.Device}}",
}

func getFormatCommandForDevice(partType PartitionType, device string, label string) (string, error) {
	cmdTemplate, exists := MkfsCommands[partType]
	if !exists || cmdTemplate == "" {
		return "", fmt.Errorf("no mkfs command available for partition type %s", partType)
	}

	// Parse and execute the template
	tmpl, err := template.New("mkfs").Parse(cmdTemplate)
	if err != nil {
		return "", fmt.Errorf("failed to parse command template: %v", err)
	}

	var cmdBuf strings.Builder
	data := struct {
		Device string
		Label  string
	}{
		Device: device,
		Label:  label,
	}

	if err := tmpl.Execute(&cmdBuf, data); err != nil {
		return "", fmt.Errorf("failed to execute command template: %v", err)
	}

	return cmdBuf.String(), nil
}
